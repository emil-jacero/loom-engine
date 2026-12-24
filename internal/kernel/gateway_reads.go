package kernel

import (
	"bytes"
	"context"
	"crypto/sha256"
	"crypto/tls"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
)

// The second form of the gateway: a read that needs no credential, such as a
// package. The step has the gateway as its proxy, and the grant names hosts.
// The gateway passes the call on by its host. An encrypted call stays
// encrypted from end to end, so the gateway sees the host and the sizes, and
// not what was read.

// ActRead is the act of a read that is passed on by its host.
const ActRead = "read"

// ProxyURL is the address that the launch sets as its web proxy, or "" when
// it has no grant for a host.
func (l *GatewayLaunch) ProxyURL() string {
	if !slices.ContainsFunc(l.grants, func(g Grant) bool { return len(g.Hosts) > 0 }) {
		return ""
	}
	return "http://loom:" + l.token + "@" + l.gateway.address
}

// isProxyRequest reports whether a caller uses the listener as its web proxy.
// A program that uses it for every call also sends it those to a connection,
// and they are taken as what they are.
func (g *Gateway) isProxyRequest(r *http.Request) bool {
	if r.Method != http.MethodConnect && r.URL.Host == g.address && strings.HasPrefix(r.URL.Path, connectionPath) {
		return false
	}
	return r.Method == http.MethodConnect || r.URL.IsAbs()
}

// proxyToken reads the token of a launch from the login for the proxy.
func proxyToken(r *http.Request) string {
	encoded, ok := strings.CutPrefix(r.Header.Get("Proxy-Authorization"), "Basic ")
	if !ok {
		return ""
	}
	login, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return ""
	}
	_, token, _ := strings.Cut(string(login), ":")
	return token
}

// serveRead passes one read on by its host, or refuses it.
func (g *Gateway) serveRead(w http.ResponseWriter, r *http.Request) {
	l, open := g.enter(proxyToken(r))
	if l == nil {
		w.Header().Set("Proxy-Authenticate", `Basic realm="loom"`)
		http.Error(w, "loom: this address belongs to no step", http.StatusProxyAuthRequired)
		return
	}
	g.serveReadOf(l, open, "", w, r)
}

// serveReadOf passes on or refuses one read of a caller that enter has found.
// The note is added to the reason of a refusal.
func (g *Gateway) serveReadOf(l *GatewayLaunch, open bool, note string, w http.ResponseWriter, r *http.Request) {
	if open {
		defer l.calls.Done()
	}
	host, port := hostOfRead(r)
	c := OutsideCall{Run: l.caller.Run, Step: l.caller.Step, Actor: l.caller.Actor, Call: newOutsideCallID(),
		Host: net.JoinHostPort(host, port), Acts: []Act{{Name: ActRead, On: host}}, Method: r.Method}
	started := time.Now()
	finish := func(outcome, reason string) {
		c.Outcome, c.Reason, c.DurationMS = outcome, short(reason), time.Since(started).Milliseconds()
		if err := g.Journal.OutsideEnd(c, nil); err != nil {
			l.notRecorded(c.Call, err)
		}
	}
	refuse := func(reason string) {
		finish(OutsideRefused, reason+note)
		http.Error(w, "loom: refused: "+reason, http.StatusForbidden)
	}

	if !open {
		refuse("the launch has ended, and its address with it")
		return
	}
	if r.Method != http.MethodConnect {
		c.Path = pathAndQuery(strings.TrimPrefix(r.URL.EscapedPath(), "/"), r.URL.RawQuery)
		if r.URL.Scheme != "http" {
			refuse("the gateway passes on http and https only")
			return
		}
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			refuse(fmt.Sprintf("a step only reads from a host, and %s is no read", r.Method))
			return
		}
	}
	grant, named := grantForHost(l.grants, host, port, r.Method == http.MethodConnect)
	if grant == nil {
		refuse(fmt.Sprintf("there is no grant to read from the host %s", c.Host))
		return
	}
	c.Grants = []Grant{*grant}
	if err := g.Journal.OutsideStart(c); err != nil {
		l.notRecorded(c.Call, err)
		http.Error(w, "loom: the read could not be recorded, so it did not go out", http.StatusInternalServerError)
		return
	}

	ctx, cancel := context.WithCancel(r.Context())
	defer cancel()
	defer context.AfterFunc(l.ctx, cancel)()
	dial := dialRead(named)
	l.moved.Store(time.Now().UnixNano())
	if r.Method != http.MethodConnect {
		finish(g.passRead(ctx, w, r, dial, &c))
		return
	}
	conn, err := dial(ctx, "tcp", c.Host)
	if err != nil {
		reason := "the host gave no answer: " + err.Error()
		finish(OutsideFailed, reason)
		http.Error(w, "loom: "+reason, http.StatusBadGateway)
		return
	}
	caller, buffered, err := http.NewResponseController(w).Hijack()
	if err != nil {
		conn.Close()
		finish(OutsideFailed, "the connection of the step could not be taken over")
		return
	}
	defer conn.Close()
	defer caller.Close()
	defer context.AfterFunc(ctx, func() {
		caller.Close()
		conn.Close()
	})()
	if _, err := io.WriteString(caller, "HTTP/1.1 200 Connection Established\r\n\r\n"); err != nil {
		finish(OutsideCut, "the caller went away before the read began")
		return
	}
	// Many sites can stand behind one host, and the greeting of an encrypted
	// read says which one is meant. Nothing has gone to the host yet.
	caller.SetReadDeadline(time.Now().Add(greetingTime)) //nolint:errcheck // the read tells
	greeting, reason := checkGreeting(buffered, host)
	if reason != "" {
		finish(OutsideRefused, reason)
		return
	}
	caller.SetReadDeadline(time.Time{}) //nolint:errcheck
	c.Sent, c.Received = tunnel(caller, io.MultiReader(bytes.NewReader(greeting), buffered), conn, &l.moved)
	finish(OutsidePassed, "")
}

// greetingTime is how long a caller has to begin an encrypted read.
const greetingTime = 30 * time.Second

// checkGreeting reads the first message of an encrypted read, which names the
// site in plain text. It returns the bytes that it read, and why the read is
// refused when it is not encrypted or names another site than the host.
func checkGreeting(from io.Reader, host string) ([]byte, string) {
	var read bytes.Buffer
	var site string
	greeted := false
	// The TLS of Go reads the greeting, and stops there.
	tls.Server(greetingConn{from: io.TeeReader(from, &read)}, &tls.Config{ //nolint:errcheck // it always stops
		GetConfigForClient: func(hello *tls.ClientHelloInfo) (*tls.Config, error) {
			greeted, site = true, strings.TrimSuffix(strings.ToLower(hello.ServerName), ".")
			return nil, errors.New("enough")
		},
	}).Handshake()
	switch {
	case !greeted:
		return nil, "a connection to a host is for an encrypted read, and this one did not begin as one"
	case site == host, site == "" && net.ParseIP(host) != nil:
		return read.Bytes(), ""
	case site == "":
		return nil, fmt.Sprintf("the encrypted read does not say that it is for %s", host)
	}
	return nil, fmt.Sprintf("the encrypted read through the host %s is for the site %s", host, site)
}

// greetingConn gives the greeting to the TLS of Go, and drops its answer.
type greetingConn struct {
	net.Conn // nil: only Read, Write and Close are used
	from     io.Reader
}

func (c greetingConn) Read(b []byte) (int, error)  { return c.from.Read(b) }
func (c greetingConn) Write(b []byte) (int, error) { return len(b), nil }
func (c greetingConn) Close() error                { return nil }

// hostOfRead is the host and the port that a proxy request names.
func hostOfRead(r *http.Request) (host, port string) {
	at, fallback := r.URL.Host, "80"
	if r.Method == http.MethodConnect {
		at, fallback = r.Host, "443"
	}
	host, port, err := net.SplitHostPort(at)
	if err != nil {
		host, port = strings.Trim(at, "[]"), fallback
	}
	return strings.TrimSuffix(strings.ToLower(host), "."), port
}

// grantForHost returns the grant that names the host, and whether the grant
// names it as an address and not as a name. A host with no port stands for
// the usual port of the call: 443, or 80 for a call that is not encrypted.
func grantForHost(grants []Grant, host, port string, encrypted bool) (*Grant, bool) {
	usual := "80"
	if encrypted {
		usual = "443"
	}
	for i, g := range grants {
		for _, h := range g.Hosts {
			if h == host && port == usual || h == net.JoinHostPort(host, port) {
				return &grants[i], net.ParseIP(host) != nil
			}
			// A * stands for names only, so it never leads to an address inside.
			if port == usual && net.ParseIP(host) == nil && hostUnder(h, host) {
				return &grants[i], false
			}
		}
	}
	return nil, false
}

// hostUnder reports whether a host of a grant with a * covers a name: * every
// name, and *.example.org each name that ends in .example.org.
func hostUnder(granted, name string) bool {
	if granted == anyHost {
		return true
	}
	under, ok := strings.CutPrefix(granted, "*.")
	return ok && strings.HasSuffix(name, "."+under)
}

// anyHost is the host of a grant to read from the whole public web.
const anyHost = "*"

// sharedAddresses is the range 100.64.0.0/10, which providers and private
// overlay networks use inside.
var sharedAddresses = netip.MustParsePrefix("100.64.0.0/10")

// dialRead opens a connection for a read. A name that leads to this computer
// or into a private network is refused, because its owner outside decides
// where it leads. A grant that names the address itself may lead there.
func dialRead(byAddress bool) func(ctx context.Context, network, address string) (net.Conn, error) {
	d := &net.Dialer{Timeout: 30 * time.Second}
	if !byAddress {
		d.Control = func(_, address string, _ syscall.RawConn) error {
			at, err := netip.ParseAddrPort(address)
			if err != nil {
				return err
			}
			ip := at.Addr().Unmap()
			if !ip.IsGlobalUnicast() || ip.IsPrivate() || sharedAddresses.Contains(ip) {
				return fmt.Errorf("its name leads to %s, an address inside", ip)
			}
			return nil
		}
	}
	return d.DialContext
}

// passRead passes on a read that is not encrypted.
func (g *Gateway) passRead(ctx context.Context, w http.ResponseWriter, r *http.Request, dial func(context.Context, string, string) (net.Conn, error), c *OutsideCall) (outcome, reason string) {
	address := url.URL{Scheme: "http", Host: c.Host, Path: r.URL.Path, RawPath: r.URL.RawPath, RawQuery: r.URL.RawQuery}
	out, err := http.NewRequestWithContext(ctx, r.Method, address.String(), nil)
	if err != nil {
		http.Error(w, "loom: the address cannot be read", http.StatusBadRequest)
		return OutsideFailed, "the address cannot be read"
	}
	out.Host = r.URL.Host
	copyHeader(out.Header, r.Header)
	transport := &http.Transport{DialContext: dial, DisableCompression: true, DisableKeepAlives: true}
	resp, err := transport.RoundTrip(out)
	if err != nil {
		reason := "the host gave no answer: " + withoutURL(err)
		http.Error(w, "loom: "+reason, http.StatusBadGateway)
		return OutsideFailed, reason
	}
	defer resp.Body.Close()
	c.HTTPStatus, c.ContentType = resp.StatusCode, resp.Header.Get("Content-Type")
	copyHeader(w.Header(), resp.Header)
	if resp.ContentLength >= 0 {
		w.Header().Set("Content-Length", fmt.Sprint(resp.ContentLength))
	}
	w.WriteHeader(resp.StatusCode)
	c.Received, err = io.Copy(w, resp.Body)
	if err != nil {
		return OutsideCut, "the read broke off before its end"
	}
	return OutsidePassed, ""
}

// tunnel copies bytes both ways until both sides are done or closed, and
// returns how many went out and came back.
func tunnel(caller net.Conn, buffered io.Reader, host net.Conn, moved *atomic.Int64) (sent, received int64) {
	var both sync.WaitGroup
	both.Go(func() {
		sent, _ = io.Copy(host, buffered)
		closeWrite(host)
	})
	both.Go(func() {
		received, _ = io.Copy(caller, movingReader{host, moved})
		closeWrite(caller)
	})
	both.Wait()
	return sent, received
}

// movingReader notes when it was last read.
type movingReader struct {
	io.Reader
	moved *atomic.Int64
}

func (r movingReader) Read(b []byte) (int, error) {
	n, err := r.Reader.Read(b)
	r.moved.Store(time.Now().UnixNano())
	return n, err
}

// closeWrite tells the other side that nothing more comes.
func closeWrite(c net.Conn) {
	if tcp, ok := c.(*net.TCPConn); ok {
		if err := tcp.CloseWrite(); err != nil && !errors.Is(err, net.ErrClosed) {
			tcp.Close()
		}
	}
}

// readFor reads from a host for a caller that is no step. The gateway makes
// the read itself, so the journal also holds its path and its reply.
func (g *Gateway) readFor(ctx context.Context, by Actor, grants []Grant, req CallRequest) (CallReply, error) {
	u, err := url.Parse(req.URL)
	if err != nil || u.Host == "" || u.User != nil || u.Scheme != "https" && u.Scheme != "http" {
		return CallReply{}, errors.New("the address of the read is no plain web address")
	}
	if req.Connection != "" || req.Path != "" {
		return CallReply{}, errors.New("a call has a connection and a path, or a URL, and not both")
	}
	encrypted := u.Scheme == "https"
	host, port := strings.TrimSuffix(strings.ToLower(u.Hostname()), "."), u.Port()
	if port == "" && encrypted {
		port = "443"
	} else if port == "" {
		port = "80"
	}
	c := OutsideCall{Actor: by, Call: newOutsideCallID(), Host: net.JoinHostPort(host, port), Method: req.Method,
		Acts: []Act{{Name: ActRead, On: host}}, Path: pathAndQuery(strings.TrimPrefix(u.EscapedPath(), "/"), u.RawQuery)}
	started := time.Now()
	finish := func(outcome, reason string, reply CallReply) (CallReply, error) {
		c.Outcome, c.Reason, c.DurationMS = outcome, short(reason), time.Since(started).Milliseconds()
		return replyOf(c, g.Journal.OutsideEnd(c, reply.Body), reply)
	}
	if req.Method != http.MethodGet && req.Method != http.MethodHead {
		return finish(OutsideRefused, fmt.Sprintf("only a read goes to a host, and %s is no read", req.Method), CallReply{})
	}
	grant, named := grantForHost(grants, host, port, encrypted)
	if grant == nil {
		return finish(OutsideRefused, fmt.Sprintf("there is no grant to read from the host %s", c.Host), CallReply{})
	}
	c.Grants = []Grant{*grant}
	out, err := http.NewRequestWithContext(ctx, req.Method, u.String(), nil)
	if err != nil {
		return CallReply{}, errors.New("the address of the read cannot be read")
	}
	copyHeader(out.Header, req.Header)
	out.Header.Del("Authorization") // a read with a credential goes through a connection
	out.Header.Del("Cookie")
	if err := g.Journal.OutsideStart(c); err != nil {
		return CallReply{Call: c.Call}, fmt.Errorf("the outside call %s could not be recorded, so it did not go out: %w", c.Call, err)
	}
	resp, err := (&http.Transport{DialContext: dialRead(named), DisableKeepAlives: true}).RoundTrip(out)
	if err != nil {
		return finish(OutsideFailed, "the host gave no answer: "+withoutURL(err), CallReply{})
	}
	defer resp.Body.Close()
	c.HTTPStatus, c.ContentType = resp.StatusCode, resp.Header.Get("Content-Type")
	reply := CallReply{Status: resp.StatusCode, Header: resp.Header}
	// The reply is in memory, so it has the limit of a kept one.
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxKeptReply+1))
	c.Received = int64(len(body))
	if err != nil {
		return finish(OutsideCut, "the reply broke off: "+err.Error(), reply)
	}
	if c.Received > maxKeptReply {
		return finish(OutsideCut, fmt.Sprintf("the reply is longer than %d bytes", maxKeptReply), reply)
	}
	kept := &keptReply{sum: sha256.New()}
	kept.add(body)
	c.Reply, reply.Body = kept.ref(), kept.body()
	return finish(OutsidePassed, "", reply)
}
