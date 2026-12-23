package kernel

import (
	"context"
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
func isProxyRequest(r *http.Request) bool {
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
		finish(OutsideRefused, reason)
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
	c.Grant = grant
	if err := g.Journal.OutsideStart(c); err != nil {
		l.notRecorded(c.Call, err)
		http.Error(w, "loom: the read could not be recorded, so it did not go out", http.StatusInternalServerError)
		return
	}

	ctx, cancel := context.WithCancel(r.Context())
	defer cancel()
	defer context.AfterFunc(l.ctx, cancel)()
	dial := dialRead(named)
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
	if _, err := io.WriteString(caller, "HTTP/1.1 200 Connection Established\r\n\r\n"); err == nil {
		c.Sent, c.Received = tunnel(ctx, caller, buffered, conn)
	}
	caller.Close()
	conn.Close()
	finish(OutsidePassed, "")
}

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
		}
	}
	return nil, false
}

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

// tunnel copies bytes both ways until both sides are done or ctx ends, and
// returns how many went out and came back.
func tunnel(ctx context.Context, caller net.Conn, buffered io.Reader, host net.Conn) (sent, received int64) {
	defer context.AfterFunc(ctx, func() {
		caller.Close()
		host.Close()
	})()
	var both sync.WaitGroup
	both.Go(func() {
		sent, _ = io.Copy(host, buffered)
		closeWrite(host)
	})
	both.Go(func() {
		received, _ = io.Copy(caller, host)
		closeWrite(caller)
	})
	both.Wait()
	return sent, received
}

// closeWrite tells the other side that nothing more comes.
func closeWrite(c net.Conn) {
	if tcp, ok := c.(*net.TCPConn); ok {
		if err := tcp.CloseWrite(); err != nil && !errors.Is(err, net.ErrClosed) {
			tcp.Close()
		}
	}
}
