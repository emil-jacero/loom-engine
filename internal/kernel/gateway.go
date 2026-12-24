package kernel

import (
	"bytes"
	"compress/gzip"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"hash"
	"io"
	"maps"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unicode"
)

// Gateway is the one door for the calls of a step to the outside, beside the
// model proxy. A step gets an address of the gateway and no credential. The
// gateway asks the connector which act a call is, checks the grants of the
// step and what the connection allows, adds the credential, passes the call
// on and writes it into the journal. A call that it refuses never goes out.
type Gateway struct {
	// Connections reads the person's connections. It is called for each
	// launch with a grant, so a changed file counts from the next launch.
	Connections func() (map[string]Connection, error)
	Journal     OutsideJournal

	client *http.Client

	mu       sync.Mutex
	address  string // of the listener, such as 172.17.0.1:40123
	launches map[string]*GatewayLaunch
}

// NewGateway returns a gateway with the connections of the person. It serves nothing before ModelProxy.Serve gives it the listener.
func NewGateway(journal OutsideJournal) *Gateway {
	return &Gateway{
		// The place of the file matters only to a step with a grant.
		Connections: func() (map[string]Connection, error) {
			path, err := ConnectionsFile()
			if err != nil {
				return nil, err
			}
			return ReadConnections(path)
		},
		Journal: journal,
		client: &http.Client{
			// A redirect goes back to the caller. A credential never follows
			// one to another host.
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		},
		launches: map[string]*GatewayLaunch{},
	}
}

// GatewayLaunch is the leave of one launch at the gateway. Its addresses work
// until Close.
type GatewayLaunch struct {
	gateway     *Gateway
	token       string
	caller      LaunchCaller
	grants      []Grant
	connections map[string]Connection
	ctx         context.Context
	cancel      context.CancelFunc
	calls       sync.WaitGroup
	moved       atomic.Int64 // when bytes of a read came last, in Unix nanoseconds

	ended      bool  // guarded by the lock of the gateway, as unrecorded is
	unrecorded error // the first entry that could not be written
}

// Open gives a launch its leave: the grants of its step, for this run. It
// refuses a grant for a connection that the person has not made.
func (g *Gateway) Open(caller LaunchCaller, grants []Grant) (*GatewayLaunch, error) {
	connections, err := g.Connections()
	if err != nil {
		return nil, err
	}
	if err := CheckConnections(caller.Workflow, caller.Step, grants, connections); err != nil {
		return nil, err
	}
	return g.open(caller, grants, connections)
}

// open gives a caller its leave, with grants that somebody has checked.
func (g *Gateway) open(caller LaunchCaller, grants []Grant, connections map[string]Connection) (*GatewayLaunch, error) {
	raw := make([]byte, 16)
	if _, err := rand.Read(raw); err != nil {
		return nil, err
	}
	l := &GatewayLaunch{gateway: g, token: hex.EncodeToString(raw), caller: caller,
		grants: forRun(grants, caller.Run), connections: connections}
	l.ctx, l.cancel = context.WithCancel(context.Background())
	g.mu.Lock()
	defer g.mu.Unlock()
	g.launches[l.token] = l
	return l, nil
}

const connectionPath = "/connection/"

// ConnectionURL is the address at which the launch reaches a connection.
func (l *GatewayLaunch) ConnectionURL(name string) string {
	return "http://" + l.gateway.address + l.connectionPrefix(name)
}

func (l *GatewayLaunch) connectionPrefix(name string) string {
	return connectionPath + l.token + "/" + name
}

// Close ends the addresses of the launch, breaks off its calls that are still
// under way, and waits until each of them is in the journal. It returns an
// error that names the first call that could not be recorded.
func (l *GatewayLaunch) Close() error {
	g := l.gateway
	g.mu.Lock()
	l.ended = true
	g.mu.Unlock()
	l.cancel()
	l.calls.Wait()
	g.mu.Lock()
	defer g.mu.Unlock()
	return l.unrecorded
}

// let ends the leave for new calls, and leaves those that are under way alone.
func (l *GatewayLaunch) let() {
	l.gateway.mu.Lock()
	defer l.gateway.mu.Unlock()
	l.ended = true
}

// enter finds the launch of a token and counts a call of it. The second
// result is false for a launch that has ended: its calls are refused, and
// the journal of its run says so.
func (g *Gateway) enter(token string) (*GatewayLaunch, bool) {
	g.mu.Lock()
	defer g.mu.Unlock()
	l := g.launches[token]
	if l == nil {
		return nil, false
	}
	if !l.ended {
		// Under the lock, so that Close waits for the call.
		l.calls.Add(1)
	}
	return l, !l.ended
}

func (l *GatewayLaunch) notRecorded(call string, err error) {
	l.gateway.mu.Lock()
	defer l.gateway.mu.Unlock()
	if l.unrecorded == nil {
		l.unrecorded = fmt.Errorf("the entry of outside call %s could not be written: %w", call, err)
	}
}

// handles reports whether a request on the shared listener is for the
// gateway and not for the model proxy.
func (g *Gateway) handles(r *http.Request) bool {
	return g.isProxyRequest(r) || strings.HasPrefix(r.URL.Path, connectionPath)
}

// ServeHTTP handles one call of a launch.
func (g *Gateway) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if g.isProxyRequest(r) {
		g.serveRead(w, r)
		return
	}
	token, rest, _ := strings.Cut(strings.TrimPrefix(r.URL.EscapedPath(), connectionPath), "/")
	name, path, _ := strings.Cut(rest, "/")
	l, open := g.enter(token)
	if l == nil {
		http.Error(w, "loom: this address belongs to no step", http.StatusForbidden)
		return
	}
	c := OutsideCall{Run: l.caller.Run, Step: l.caller.Step, Actor: l.caller.Actor,
		Call: newOutsideCallID(), Connection: name, Method: r.Method, Path: pathAndQuery(path, r.URL.RawQuery)}
	if !open {
		c.Outcome, c.Reason = OutsideRefused, "the launch has ended, and its address with it"
		if err := g.Journal.OutsideEnd(c, nil); err != nil {
			http.Error(w, "loom: refused: "+c.Reason+", and the refusal could not be recorded", http.StatusInternalServerError)
			return
		}
		http.Error(w, "loom: refused: "+c.Reason, http.StatusForbidden)
		return
	}
	defer l.calls.Done()

	// A call ends with its launch, also when its body is still on the way.
	ctx, cancel := context.WithCancel(r.Context())
	defer cancel()
	control := http.NewResponseController(w)
	defer context.AfterFunc(l.ctx, func() {
		cancel()
		control.SetReadDeadline(time.Unix(1, 0))  //nolint:errcheck // the connection has gone
		control.SetWriteDeadline(time.Unix(1, 0)) //nolint:errcheck
	})()

	p := passing{gateway: g, call: c, path: path, workflow: l.caller.Workflow, grants: l.grants,
		connections: l.connections, address: l.ConnectionURL(name)}
	end, err := p.pass(w, r.WithContext(ctx))
	if err != nil {
		l.notRecorded(c.Call, err)
	}
	if end.Outcome == OutsideCut {
		// The caller must see that the reply did not end well.
		panic(http.ErrAbortHandler)
	}
}

// pathAndQuery is the path of a call as the journal keeps it.
func pathAndQuery(path, query string) string {
	if query != "" {
		return "/" + path + "?" + query
	}
	return "/" + path
}

// passing is one call on its way through the gateway.
type passing struct {
	gateway     *Gateway
	call        OutsideCall
	path        string // after the address of the connection, as it was sent
	workflow    string
	grants      []Grant
	connections map[string]Connection
	address     string // of the connection at the gateway, or empty
	dropReply   bool   // the entry names the reply by its digest, and no body is kept
}

// startOfBody is how much of a body a connector gets to see.
const startOfBody = 64 << 10

// maxKeptReply is the most bytes of a reply that the store keeps. A variable,
// so that a test can lower it.
var maxKeptReply int64 = 64 << 20

// pass checks a call, passes it on and records it. It returns the call as it
// ended, and an error when an entry of the journal could not be written.
func (p *passing) pass(w http.ResponseWriter, r *http.Request) (OutsideCall, error) {
	started := time.Now()
	finish := func(outcome, reason string, reply []byte) (OutsideCall, error) {
		p.call.Outcome, p.call.Reason = outcome, short(reason)
		p.call.DurationMS = time.Since(started).Milliseconds()
		return p.call, p.gateway.Journal.OutsideEnd(p.call, reply)
	}
	refuse := func(reason string) (OutsideCall, error) {
		end, err := finish(OutsideRefused, reason, nil)
		http.Error(w, "loom: refused: "+reason, http.StatusForbidden)
		return end, err
	}

	if !slices.ContainsFunc(p.grants, func(g Grant) bool { return g.Connection == p.call.Connection }) {
		return refuse(fmt.Sprintf("there is no grant for a connection %q", p.call.Connection))
	}
	conn, there := p.connections[p.call.Connection]
	if !there {
		return refuse(fmt.Sprintf("the file of connections has no connection %q", p.call.Connection))
	}
	p.call.Connector = conn.Connector
	k := connectors[conn.Connector]

	start, whole, err := readStart(r.Body)
	if err != nil {
		return refuse("the body of the call could not be read")
	}
	seen, err := p.look(r, start, whole)
	if err != nil {
		return refuse(err.Error())
	}
	acts, err := k.judge(seen)
	if err != nil {
		return refuse(err.Error())
	}
	p.call.Acts = acts
	if reason := p.allow(conn); reason != "" {
		return refuse(reason)
	}

	key, err := conn.readCredential(r.Context())
	if err != nil {
		end, jerr := finish(OutsideFailed, "the credential of the connection could not be read: "+err.Error(), nil)
		http.Error(w, "loom: the credential of the connection "+p.call.Connection+" could not be read; the journal of the run says why", http.StatusBadGateway)
		return end, jerr
	}
	out, secrets, err := p.outgoing(r, conn, k, key, start, whole)
	if err != nil {
		return refuse(err.Error())
	}
	scrub := newScrubber(secrets...)
	scrub.marks = k.marks(p.path)

	// The call is on record before it goes out. A call that cannot be
	// recorded does not go out.
	if err := p.gateway.Journal.OutsideStart(p.call); err != nil {
		http.Error(w, "loom: the call could not be recorded, so it did not go out", http.StatusInternalServerError)
		return p.call, err
	}
	sent := &countingReader{from: out.Body}
	if out.Body != nil && out.Body != http.NoBody {
		out.Body = sent
	}
	resp, err := p.gateway.client.Do(out)
	p.call.Sent = sent.n.Load()
	if err != nil {
		reason := scrub.text("the service gave no answer: " + withoutURL(err))
		end, jerr := finish(OutsideFailed, reason, nil)
		http.Error(w, "loom: "+reason, http.StatusBadGateway)
		return end, jerr
	}
	defer resp.Body.Close()
	p.call.HTTPStatus = resp.StatusCode
	p.call.ContentType = scrub.text(resp.Header.Get("Content-Type"))
	if enc := resp.Header.Get("Content-Encoding"); enc != "" && enc != "identity" {
		reason := fmt.Sprintf("the reply came in the encoding %q, which the gateway cannot read, so it could hold the credential", enc)
		end, jerr := finish(OutsideFailed, reason, nil)
		http.Error(w, "loom: "+reason, http.StatusBadGateway)
		return end, jerr
	}
	p.replyHeader(w.Header(), resp, conn, k, scrub)
	w.WriteHeader(resp.StatusCode)
	// The caller gets the head of the reply also when the body takes time.
	http.NewResponseController(w).Flush() //nolint:errcheck // the first write tells

	kept := &keptReply{sum: sha256.New()}
	err = copyScrubbed(w, resp.Body, scrub, kept)
	p.call.Sent, p.call.Received = sent.n.Load(), kept.size
	p.call.Reply = kept.ref()
	body := kept.body()
	if p.dropReply {
		body = nil
	}
	if err != nil {
		return finish(OutsideCut, scrub.text(err.Error()), body)
	}
	return finish(OutsidePassed, "", body)
}

// allow checks each act of the call against the grants of the caller and
// against what the connection allows. It returns why the call is refused, or
// "", and sets the grants of the call. A call with several acts, such as a
// push of two branches, needs leave for each.
func (p *passing) allow(conn Connection) string {
	if len(conn.Workflows) > 0 && p.workflow == "" {
		return fmt.Sprintf("the connection %s is only for the workflows that it names, and this caller is no workflow", p.call.Connection)
	}
	if len(conn.Workflows) > 0 && !slices.Contains(conn.Workflows, p.workflow) {
		return fmt.Sprintf("the connection %s is not for the workflow %q", p.call.Connection, p.workflow)
	}
	var used []int
	for _, act := range p.call.Acts {
		i := slices.IndexFunc(p.grants, func(g Grant) bool { return g.Connection == p.call.Connection && g.covers(act) })
		if i < 0 {
			return fmt.Sprintf("there is no grant to %s at the connection %s", act, p.call.Connection)
		}
		if !slices.Contains(conn.Acts, act.Name) || len(conn.On) > 0 && !coversThing(conn.On, act.On) {
			return fmt.Sprintf("the connection %s does not allow to %s", p.call.Connection, act)
		}
		if !slices.Contains(used, i) {
			used = append(used, i)
		}
	}
	for _, i := range used {
		p.call.Grants = append(p.call.Grants, p.grants[i])
	}
	return ""
}

// look puts a call into the form that a connector gets. It refuses a path
// that the service could read in another way than the connector.
func (p *passing) look(r *http.Request, start []byte, whole bool) (connectorCall, error) {
	seen := connectorCall{Method: r.Method, Path: p.path, Start: start, Whole: whole}
	query, err := url.ParseQuery(r.URL.RawQuery)
	if err != nil {
		return seen, errors.New("the query of the call cannot be read")
	}
	seen.Query = query
	parts := strings.Split(p.path, "/")
	for i, part := range parts {
		segment, err := url.PathUnescape(part)
		if err != nil || segment == "" && i < len(parts)-1 ||
			slices.ContainsFunc(strings.Split(segment, "/"), func(s string) bool { return s == "." || s == ".." }) ||
			strings.ContainsFunc(segment, func(r rune) bool { return r < ' ' || r == 0x7f || r == '\\' || r == '#' }) {
			return seen, errors.New("the path of the call is not a plain one")
		}
		seen.Segments = append(seen.Segments, segment)
	}
	switch enc := r.Header.Get("Content-Encoding"); enc {
	case "", "identity":
	case "gzip":
		zr, err := gzip.NewReader(bytes.NewReader(start))
		if err != nil {
			return seen, errors.New("the body of the call says gzip and is none")
		}
		plain, err := io.ReadAll(io.LimitReader(zr, startOfBody+1))
		if len(plain) > startOfBody {
			plain, whole = plain[:startOfBody], false
		}
		seen.Start, seen.Whole = plain, whole && err == nil
	default:
		return seen, fmt.Errorf("the body of the call has the encoding %q, which the gateway cannot read", enc)
	}
	return seen, nil
}

// readStart reads the start of a body, and says whether that was all.
func readStart(body io.Reader) ([]byte, bool, error) {
	if body == nil {
		return nil, true, nil
	}
	start, err := io.ReadAll(io.LimitReader(body, startOfBody))
	return start, err == nil && len(start) < startOfBody, err
}

// droppedOnTheWayOut are the headers of a caller that do not go out: what
// could be a credential, what names Loom's own address, what could make the
// service take the call for another one than the connector judged, and what
// asks for a part of a reply: the gateway finds a credential only when it is
// whole.
var droppedOnTheWayOut = []string{
	"Authorization", "Cookie", "Referer", "Origin", "Accept-Encoding", "Expect", "Range", "If-Range",
	"Forwarded", "X-Forwarded-For", "X-Forwarded-Host", "X-Forwarded-Proto",
	"X-Http-Method-Override", "X-Http-Method", "X-Method-Override", "X-Original-Url", "X-Rewrite-Url",
}

// outgoing builds the call as it goes to the service, with the credential. It
// returns the secret texts that it added.
func (p *passing) outgoing(r *http.Request, conn Connection, k connector, key string, start []byte, whole bool) (*http.Request, []string, error) {
	base, rest := k.route(conn, p.path)
	address := strings.TrimSuffix(base, "/") + "/" + rest
	if r.URL.RawQuery != "" {
		address += "?" + r.URL.RawQuery
	}
	var body io.Reader = bytes.NewReader(start)
	if !whole {
		body = io.MultiReader(body, r.Body)
	}
	out, err := http.NewRequestWithContext(r.Context(), r.Method, address, body)
	if err != nil {
		return nil, nil, errors.New("the call has no address that can be read")
	}
	if !whole {
		out.ContentLength = r.ContentLength
	}
	copyHeader(out.Header, r.Header)
	for _, name := range droppedOnTheWayOut {
		out.Header.Del(name)
	}
	return out, k.authorize(out.Header, conn, p.path, key), nil
}

// replyHeader copies the headers of a reply, with no credential in them. A
// redirect to the service itself comes back to the gateway.
func (p *passing) replyHeader(to http.Header, resp *http.Response, conn Connection, k connector, scrub *scrubber) {
	copyHeader(to, resp.Header)
	to.Del("Set-Cookie")
	to.Del("Content-Encoding")
	for name, values := range to {
		for i, v := range values {
			to[name][i] = scrub.text(v)
		}
	}
	if resp.ContentLength >= 0 {
		to.Set("Content-Length", fmt.Sprint(resp.ContentLength))
	}
	// A relative address would lead to another place at the gateway than at
	// the service.
	location := ""
	if at, err := resp.Location(); err == nil && p.address != "" {
		location = scrub.text(at.String())
		to.Set("Location", location)
	}
	base, _ := k.route(conn, p.path)
	base = strings.TrimSuffix(base, "/")
	if !strings.HasPrefix(location, base+"/") {
		return
	}
	// The part of the path that the connector took off, such as api/v3, goes
	// back in front.
	_, rest := k.route(conn, p.path)
	to.Set("Location", p.address+"/"+strings.TrimSuffix(p.path, rest)+strings.TrimPrefix(location, base+"/"))
}

// copyScrubbed passes a body on as it arrives, with no credential in it.
func copyScrubbed(w http.ResponseWriter, body io.Reader, scrub *scrubber, kept *keptReply) error {
	flush := http.NewResponseController(w).Flush
	send := func(b []byte) error {
		if len(b) == 0 {
			return nil
		}
		kept.add(b)
		if _, err := w.Write(b); errors.Is(err, errReplyTooLong) {
			return err
		} else if err != nil {
			return errors.New("the caller stopped reading the reply")
		}
		flush() //nolint:errcheck // the next write tells
		return nil
	}
	buf := make([]byte, 32<<10)
	for {
		n, err := body.Read(buf)
		if serr := send(scrub.next(buf[:n])); serr != nil {
			return serr
		}
		if err == nil {
			continue
		}
		if serr := send(scrub.rest()); serr != nil {
			return serr
		}
		if errors.Is(err, io.EOF) {
			return nil
		}
		return fmt.Errorf("the reply broke off: %w", err)
	}
}

// keptReply counts and digests a reply, and keeps it up to maxKeptReply.
type keptReply struct {
	sum  hash.Hash
	size int64
	data bytes.Buffer
}

func (k *keptReply) add(b []byte) {
	k.sum.Write(b)
	k.size += int64(len(b))
	if k.size <= maxKeptReply {
		k.data.Write(b)
	} else {
		k.data = bytes.Buffer{}
	}
}

// body returns the bytes to keep, or nil for a reply past the limit.
func (k *keptReply) body() []byte {
	if k.size > maxKeptReply {
		return nil
	}
	return append([]byte{}, k.data.Bytes()...)
}

func (k *keptReply) ref() *OutsideReply {
	return &OutsideReply{BodyRef: BodyRef{Digest: hex.EncodeToString(k.sum.Sum(nil)), Size: k.size}}
}

// countingReader counts the bytes of a body as they go out. The transport may
// still read it while the reply arrives.
type countingReader struct {
	from io.ReadCloser
	n    atomic.Int64
}

func (c *countingReader) Read(b []byte) (int, error) {
	n, err := c.from.Read(b)
	c.n.Add(int64(n))
	return n, err
}

func (c *countingReader) Close() error { return c.from.Close() }

// withoutURL is the text of an error of the client without the address of
// the call, which the journal holds apart.
func withoutURL(err error) string {
	var u *url.Error
	if errors.As(err, &u) {
		return u.Err.Error()
	}
	return err.Error()
}

// RefusedCall is the error of a call that the gateway refused.
type RefusedCall struct{ Reason string }

func (e *RefusedCall) Error() string { return "refused: " + e.Reason }

// BrokenCall is the error of a call that was allowed and gave no whole reply:
// its outcome is OutsideFailed or OutsideCut.
type BrokenCall struct{ Outcome, Reason string }

func (e *BrokenCall) Error() string { return e.Outcome + ": " + e.Reason }

// ErrBadCall is the error of a call that is not well formed. It is no call
// yet: nothing went out, and the journal does not hold it.
var ErrBadCall = errors.New("the call is not well formed")

// CallRequest is a call to the outside of a caller that is no step.
type CallRequest struct {
	Connection string
	Method     string
	Path       string // after the address of the service, with its query
	// URL is the whole address of a read that needs no credential, in place
	// of Connection and Path. The grant names its host.
	URL    string
	Header http.Header
	Body   []byte
	// DropReply keeps the body of the reply out of the store. The entry still
	// holds its digest and its size.
	DropReply bool
}

// check refuses a call that is not well formed.
func (req CallRequest) check(grants []Grant) error {
	for i, g := range grants {
		for _, value := range slices.Concat([]string{g.Connection}, g.Acts, g.On, g.Hosts) {
			if strings.Contains(value, "{memory:") {
				return fmt.Errorf("%w: grant %d has the value %q, and only a run has a memory to read it from", ErrBadCall, i+1, value)
			}
		}
		if err := g.check(); err != nil {
			return fmt.Errorf("%w: grant %d %w", ErrBadCall, i+1, err)
		}
	}
	switch {
	case req.Method == "":
		return fmt.Errorf("%w: it names no method", ErrBadCall)
	case req.URL != "" && (req.Connection != "" || req.Path != ""):
		return fmt.Errorf("%w: a call has a connection and a path, or a URL, and not both", ErrBadCall)
	case req.URL == "" && req.Connection == "":
		return fmt.Errorf("%w: it names no connection and no URL", ErrBadCall)
	case req.URL != "" && len(req.Body) > 0 && (req.Method == http.MethodGet || req.Method == http.MethodHead):
		return fmt.Errorf("%w: a read from a host sends no body", ErrBadCall)
	}
	if _, query, _ := strings.Cut(req.URL+req.Path, "?"); strings.Contains(query, " ") {
		return fmt.Errorf("%w: its query holds a space, which is written %%20", ErrBadCall)
	}
	for name, values := range req.Header {
		if !headerName.MatchString(name) {
			return fmt.Errorf("%w: %q is no name of a header", ErrBadCall, name)
		}
		for _, value := range values {
			if strings.ContainsFunc(value, func(r rune) bool { return unicode.IsControl(r) && r != '\t' }) {
				return fmt.Errorf("%w: the header %s holds a line break or another control character", ErrBadCall, name)
			}
		}
	}
	return nil
}

// headerName is what HTTP allows as the name of a header.
var headerName = regexp.MustCompile("^[A-Za-z0-9!#$%&'*+.^_`|~-]+$")

// CallReply is the reply of the service, with no credential in it.
type CallReply struct {
	Call   string // the id of its journal entry
	Status int
	Header http.Header
	Body   []byte
}

// Call makes one call to the outside for a caller that is no step, such as
// the check of a trigger. It goes the same way as the call of a step: the
// connector, the grants, the credential and the journal, whose entry then
// names no run. A refused call gives a *RefusedCall.
// One that gave no whole reply gives a *BrokenCall, and one that is not well
// formed an ErrBadCall.
func (g *Gateway) Call(ctx context.Context, by Actor, grants []Grant, req CallRequest) (CallReply, error) {
	if err := req.check(grants); err != nil {
		return CallReply{}, err
	}
	if req.URL != "" {
		return g.readFor(ctx, by, grants, req)
	}
	u, err := url.Parse("/" + strings.TrimPrefix(req.Path, "/"))
	if err != nil || u.Host != "" {
		return CallReply{}, fmt.Errorf("%w: the path %q cannot be read", ErrBadCall, req.Path)
	}
	r, err := http.NewRequestWithContext(ctx, req.Method, u.String(), bytes.NewReader(req.Body))
	if err != nil {
		return CallReply{}, fmt.Errorf("%w: %w", ErrBadCall, err)
	}
	maps.Copy(r.Header, req.Header)
	path := strings.TrimPrefix(u.EscapedPath(), "/")
	call := OutsideCall{Actor: by, Call: newOutsideCallID(), Connection: req.Connection, Method: r.Method,
		Path: pathAndQuery(path, u.RawQuery)}
	connections, err := g.Connections()
	if err != nil {
		// Nobody watches this caller, so the journal says what is wrong.
		call.Outcome, call.Reason = OutsideFailed, short(err.Error())
		return replyOf(call, g.Journal.OutsideEnd(call, nil), CallReply{})
	}
	p := passing{gateway: g, path: path, grants: grants, connections: connections, dropReply: req.DropReply, call: call}
	w := &memoryReply{header: http.Header{}}
	end, err := p.pass(w, r)
	return replyOf(end, err, CallReply{Status: w.status, Header: w.header, Body: w.body.Bytes()})
}

// replyOf is what a caller that is no step gets for a call that has ended.
func replyOf(end OutsideCall, err error, reply CallReply) (CallReply, error) {
	reply.Call = end.Call
	switch {
	case err != nil:
		return CallReply{Call: end.Call}, fmt.Errorf("the outside call %s could not be recorded: %w", end.Call, err)
	case end.Outcome == OutsideRefused:
		return CallReply{Call: end.Call}, &RefusedCall{Reason: end.Reason}
	case end.Outcome != OutsidePassed:
		return reply, &BrokenCall{Outcome: end.Outcome, Reason: end.Reason}
	}
	return reply, nil
}

// errReplyTooLong ends a reply that is too long for a caller that gets it
// whole.
var errReplyTooLong = errors.New("the reply is too long")

// memoryReply is a ResponseWriter that keeps the reply, up to maxKeptReply.
type memoryReply struct {
	header http.Header
	status int
	body   bytes.Buffer
}

func (m *memoryReply) Header() http.Header { return m.header }
func (m *memoryReply) WriteHeader(status int) {
	if m.status == 0 {
		m.status = status
	}
}
func (m *memoryReply) Write(b []byte) (int, error) {
	m.WriteHeader(http.StatusOK)
	if int64(m.body.Len()+len(b)) > maxKeptReply {
		return 0, fmt.Errorf("%w: it has more than %d bytes", errReplyTooLong, maxKeptReply)
	}
	return m.body.Write(b)
}
