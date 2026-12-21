package kernel

import (
	"bufio"
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"
)

// ModelProxy stands between the Dagger engine and the Anthropic API
// (ADR 0007). Dagger adds tools of its own to every model call and has no
// option that leaves them out. The proxy takes them out of each request,
// except the ones the step's topology names, and it does not pass on a reply
// that calls one of the others. It records each model call in the journal:
// an entry before the call goes out, and one after its reply (ADR 0021).
type ModelProxy struct {
	upstream *url.URL
	client   *http.Client
	listener net.Listener
	server   *http.Server
	calls    CallJournal // nil records nothing

	mu       sync.Mutex
	launches map[string]*ProxyLaunch
}

// ProxyLaunch is the address of one launch. Dagger sends the launch's model
// calls there, so the proxy knows which step a call belongs to.
type ProxyLaunch struct {
	URL string // the value of ANTHROPIC_BASE_URL for the launch

	proxy     *ModelProxy
	token     string
	run, step string // where the launch's calls are recorded
	keep      map[string]bool
	refused   string // the first tool the model called without leave
}

const (
	defaultUpstream = "https://api.anthropic.com"
	bridgeInterface = "docker0"
	maxModelBody    = 256 << 20
)

// StartModelProxy listens on an address that the Dagger engine can reach and
// passes calls on to upstream. An empty listen address means the Docker
// bridge, where a local engine runs. An empty upstream means the Anthropic
// API. calls is where the proxy records each model call; nil records none.
func StartModelProxy(listen, upstream string, calls CallJournal) (*ModelProxy, error) {
	if upstream == "" {
		upstream = defaultUpstream
	}
	up, err := url.Parse(upstream)
	if err != nil || up.Host == "" {
		return nil, fmt.Errorf("model proxy: %q is not the address of a model API", upstream)
	}
	if listen == "" {
		ip, err := interfaceAddr(bridgeInterface)
		if err != nil {
			return nil, fmt.Errorf("model proxy: %w: set LOOM_PROXY_ADDR to an address that the Dagger engine can reach", err)
		}
		listen = net.JoinHostPort(ip, "0")
	}
	ln, err := net.Listen("tcp", listen)
	if err != nil {
		return nil, fmt.Errorf("model proxy: %w", err)
	}
	p := &ModelProxy{
		upstream: up,
		client:   &http.Client{}, // no time limit: a reply can stream for minutes
		listener: ln,
		calls:    calls,
		launches: map[string]*ProxyLaunch{},
	}
	p.server = &http.Server{Handler: p, ReadHeaderTimeout: 30 * time.Second}
	go p.server.Serve(ln) //nolint:errcheck // it returns when Close is called
	return p, nil
}

// Close stops the proxy and ends the calls that are passing through it.
func (p *ModelProxy) Close() error { return p.server.Close() }

// Open gives a launch its own address. builtin names the tools of Dagger's
// own that the launch's model may see and call. run and step name the run
// and the step whose journal records the launch's model calls.
func (p *ModelProxy) Open(builtin []string, run, step string) (*ProxyLaunch, error) {
	raw := make([]byte, 16)
	if _, err := rand.Read(raw); err != nil {
		return nil, err
	}
	l := &ProxyLaunch{proxy: p, token: hex.EncodeToString(raw), run: run, step: step, keep: map[string]bool{}}
	for _, name := range builtin {
		l.keep[name] = true
	}
	l.URL = "http://" + p.listener.Addr().String() + "/launch/" + l.token
	p.mu.Lock()
	p.launches[l.token] = l
	p.mu.Unlock()
	return l, nil
}

// Close ends the launch's address. It returns the tool that the model called
// without leave, or "" when there was none.
func (l *ProxyLaunch) Close() string {
	l.proxy.mu.Lock()
	defer l.proxy.mu.Unlock()
	delete(l.proxy.launches, l.token)
	return l.refused
}

func (l *ProxyLaunch) refuse(tool string) {
	l.proxy.mu.Lock()
	defer l.proxy.mu.Unlock()
	if l.refused == "" {
		l.refused = tool
	}
}

func refusal(tool string) string {
	return fmt.Sprintf("the model called %s, which this step does not allow", tool)
}

// ServeHTTP handles one model call of a launch.
func (p *ModelProxy) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	token, path, _ := strings.Cut(strings.TrimPrefix(r.URL.Path, "/launch/"), "/")
	p.mu.Lock()
	l := p.launches[token]
	p.mu.Unlock()
	if l == nil || !strings.HasPrefix(r.URL.Path, "/launch/") {
		apiError(w, http.StatusForbidden, "permission_error", "loom: this address belongs to no running step")
		return
	}
	if r.Method != http.MethodPost || path != "v1/messages" {
		apiError(w, http.StatusNotFound, "not_found_error", "loom: the model proxy passes on only POST /v1/messages, not "+r.Method+" /"+path)
		return
	}

	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxModelBody))
	if err != nil {
		apiError(w, http.StatusBadRequest, "invalid_request_error", "loom: the request could not be read: "+err.Error())
		return
	}
	body, err = filterTools(body, l.keep)
	if err != nil {
		// A call that the proxy cannot read is not passed on.
		apiError(w, http.StatusBadRequest, "invalid_request_error", "loom: the request is not a Messages API call: "+err.Error())
		return
	}
	// The call is on record before it goes out, with the body as it goes
	// out. A call that cannot be recorded does not go out.
	call, err := p.recordStart(l, body)
	if err != nil {
		apiError(w, http.StatusInternalServerError, "api_error", "loom: the model call could not be recorded: "+err.Error())
		return
	}
	started := time.Now()

	out, err := http.NewRequestWithContext(r.Context(), http.MethodPost, p.upstream.JoinPath(path).String(), bytes.NewReader(body))
	if err != nil {
		apiError(w, http.StatusInternalServerError, "api_error", "loom: "+err.Error())
		return
	}
	out.URL.RawQuery = r.URL.RawQuery
	copyHeader(out.Header, r.Header)
	// Go asks for gzip itself and decodes it, so the proxy can read the reply.
	out.Header.Del("Accept-Encoding")
	resp, err := p.client.Do(out)
	if err != nil {
		apiError(w, http.StatusBadGateway, "api_error", "loom: the model API could not be reached: "+err.Error())
		return
	}
	defer resp.Body.Close()

	copyHeader(w.Header(), resp.Header)
	w.Header().Del("Content-Length")
	w.Header().Del("Content-Encoding")
	if strings.HasPrefix(resp.Header.Get("Content-Type"), "text/event-stream") {
		p.stream(w, resp, l)
		return
	}

	reply, err := io.ReadAll(io.LimitReader(resp.Body, maxModelBody))
	if err != nil {
		apiError(w, http.StatusBadGateway, "api_error", "loom: the reply could not be read: "+err.Error())
		return
	}
	if tool := calledInMessage(reply, l.keep); tool != "" {
		l.refuse(tool)
		apiError(w, http.StatusBadRequest, "invalid_request_error", "loom: "+refusal(tool))
		return
	}
	w.WriteHeader(resp.StatusCode)
	w.Write(reply) //nolint:errcheck // the engine has gone away
	if call != "" && resp.StatusCode >= 200 && resp.StatusCode < 300 {
		p.recordEnd(l, call, resp, reply, started)
	}
}

// recordStart writes the start entry of a model call with its request body,
// and returns the id of the call. With no journal it records nothing and
// returns "".
func (p *ModelProxy) recordStart(l *ProxyLaunch, body []byte) (string, error) {
	if p.calls == nil {
		return "", nil
	}
	var head struct {
		Model  string `json:"model"`
		Stream bool   `json:"stream"`
	}
	json.Unmarshal(body, &head) //nolint:errcheck // filterTools has read it
	// A new id is drawn when the run already has a call of the drawn id.
	const draws = 8
	var err error
	for range draws {
		start := ModelCallStart{Run: l.run, Step: l.step, Call: newCallID(), Model: head.Model, Stream: head.Stream}
		if err = p.calls.CallStart(start, body); err == nil {
			return start.Call, nil
		}
		if !errors.Is(err, ErrCallTaken) {
			return "", err
		}
	}
	return "", err
}

// recordEnd writes the end entry of a model call whose JSON reply has been
// passed on, with the reply body as the step got it.
func (p *ModelProxy) recordEnd(l *ProxyLaunch, call string, resp *http.Response, reply []byte, started time.Time) {
	end := readReply(reply)
	end.Run, end.Step, end.Call = l.run, l.step, call
	end.Status = CallOK
	end.HTTPStatus = resp.StatusCode
	end.RequestID = resp.Header.Get("request-id")
	end.DurationMS = time.Since(started).Milliseconds()
	if err := p.calls.CallEnd(end, reply); err != nil {
		fmt.Fprintf(os.Stderr, "loom: model proxy: the end of model call %s of run %s could not be recorded: %v\n", call, l.run, err)
	}
}

// newCallID returns a short random id such as c-3fa91c.
func newCallID() string {
	b := make([]byte, 3)
	rand.Read(b) // never fails (crypto/rand)
	return "c-" + hex.EncodeToString(b)
}

// readReply puts the content of a JSON reply into thinking, text and tool
// calls, with its stop reason and usage.
func readReply(reply []byte) ModelCallEnd {
	var m struct {
		Content []struct {
			Type     string          `json:"type"`
			Thinking string          `json:"thinking"`
			Text     string          `json:"text"`
			ID       string          `json:"id"`
			Name     string          `json:"name"`
			Input    json.RawMessage `json:"input"`
		} `json:"content"`
		StopReason string          `json:"stop_reason"`
		Usage      json.RawMessage `json:"usage"`
	}
	var end ModelCallEnd
	if json.Unmarshal(reply, &m) != nil {
		return end
	}
	end.StopReason, end.Usage = m.StopReason, m.Usage
	for _, b := range m.Content {
		switch b.Type {
		case "thinking":
			end.Thinking = append(end.Thinking, Thinking{Text: b.Thinking})
		case "text":
			end.Text = append(end.Text, b.Text)
		case "tool_use":
			end.ToolCalls = append(end.ToolCalls, ToolCall{ID: b.ID, Name: b.Name, Input: b.Input})
		}
	}
	return end
}

// stream passes a streamed reply on, one event at a time. An event that
// starts a call to a tool the step does not allow is not passed on: the
// reply ends there with an error, so Dagger never runs the tool.
func (p *ModelProxy) stream(w http.ResponseWriter, resp *http.Response, l *ProxyLaunch) {
	w.WriteHeader(resp.StatusCode)
	flush := http.NewResponseController(w).Flush
	in := bufio.NewReader(resp.Body)
	var event []byte
	for {
		line, err := in.ReadBytes('\n')
		event = append(event, line...)
		if blank := len(bytes.TrimRight(line, "\r\n")) == 0; blank || err != nil {
			if tool := calledInEvent(event, l.keep); tool != "" {
				l.refuse(tool)
				msg, _ := json.Marshal(apiErrorBody("invalid_request_error", "loom: "+refusal(tool)))
				fmt.Fprintf(w, "event: error\ndata: %s\n\n", msg)
				flush() //nolint:errcheck
				panic(http.ErrAbortHandler)
			}
			if _, werr := w.Write(event); werr != nil {
				return
			}
			flush() //nolint:errcheck
			event = event[:0]
		}
		if errors.Is(err, io.EOF) {
			return
		}
		if err != nil {
			// The model API ended the reply early. The engine must see that.
			panic(http.ErrAbortHandler)
		}
	}
}

// filterTools takes Dagger's own tools out of a Messages API request, except
// the ones in keep. Every other field passes unchanged.
func filterTools(body []byte, keep map[string]bool) ([]byte, error) {
	var req map[string]json.RawMessage
	if err := json.Unmarshal(body, &req); err != nil {
		return nil, err
	}
	raw, ok := req["tools"]
	if !ok {
		return body, nil
	}
	var tools []json.RawMessage
	if err := json.Unmarshal(raw, &tools); err != nil {
		return nil, fmt.Errorf("tools: %w", err)
	}
	kept := make([]json.RawMessage, 0, len(tools))
	for _, tool := range tools {
		var named struct {
			Name string `json:"name"`
		}
		if err := json.Unmarshal(tool, &named); err != nil {
			return nil, fmt.Errorf("tools: %w", err)
		}
		if !isBuiltinTool(named.Name) || keep[named.Name] {
			kept = append(kept, tool)
		}
	}
	if len(kept) == len(tools) {
		return body, nil
	}
	if len(kept) == 0 {
		delete(req, "tools")
		delete(req, "tool_choice")
	} else {
		list, err := marshalPlain(kept)
		if err != nil {
			return nil, err
		}
		req["tools"] = list
	}
	return marshalPlain(req)
}

// marshalPlain encodes v without changing <, > and & in its strings.
func marshalPlain(v any) (json.RawMessage, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		return nil, err
	}
	return bytes.TrimRight(buf.Bytes(), "\n"), nil
}

// isBuiltinTool tells Dagger's own tools from a module's. Dagger lowers the
// first letter of a module function's name, and its own tools all start with
// an upper-case letter. So a tool that a later Dagger version adds is also
// one of its own here.
func isBuiltinTool(name string) bool {
	r, _ := utf8.DecodeRuneInString(name)
	return unicode.IsUpper(r)
}

// calledInEvent returns the tool that a server-sent event starts a call to,
// if it is one of Dagger's own and not in keep.
func calledInEvent(event []byte, keep map[string]bool) string {
	for line := range bytes.Lines(event) {
		data, ok := bytes.CutPrefix(line, []byte("data:"))
		if !ok {
			continue
		}
		var e struct {
			Type  string       `json:"type"`
			Block contentBlock `json:"content_block"`
		}
		if json.Unmarshal(data, &e) != nil || e.Type != "content_block_start" {
			continue
		}
		if e.Block.forbidden(keep) {
			return e.Block.Name
		}
	}
	return ""
}

// calledInMessage does the same for a reply that is not streamed.
func calledInMessage(reply []byte, keep map[string]bool) string {
	var m struct {
		Content []contentBlock `json:"content"`
	}
	if json.Unmarshal(reply, &m) != nil {
		return ""
	}
	for _, b := range m.Content {
		if b.forbidden(keep) {
			return b.Name
		}
	}
	return ""
}

type contentBlock struct {
	Type string `json:"type"`
	Name string `json:"name"`
}

func (b contentBlock) forbidden(keep map[string]bool) bool {
	return b.Type == "tool_use" && isBuiltinTool(b.Name) && !keep[b.Name]
}

// hopHeaders belong to one connection and are not passed on.
var hopHeaders = map[string]bool{
	"Connection": true, "Keep-Alive": true, "Proxy-Authenticate": true, "Proxy-Authorization": true,
	"Te": true, "Trailer": true, "Transfer-Encoding": true, "Upgrade": true, "Content-Length": true,
}

func copyHeader(dst, src http.Header) {
	for name, values := range src {
		if !hopHeaders[name] {
			dst[name] = append([]string(nil), values...)
		}
	}
}

func apiErrorBody(kind, message string) map[string]any {
	return map[string]any{"type": "error", "error": map[string]string{"type": kind, "message": message}}
}

// apiError answers in the shape of an Anthropic API error, so the message
// reaches the error that Dagger reports.
func apiError(w http.ResponseWriter, status int, kind, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(apiErrorBody(kind, message)) //nolint:errcheck
}

func interfaceAddr(name string) (string, error) {
	iface, err := net.InterfaceByName(name)
	if err != nil {
		return "", fmt.Errorf("no network interface %s", name)
	}
	addrs, err := iface.Addrs()
	if err != nil {
		return "", err
	}
	for _, a := range addrs {
		if ipnet, ok := a.(*net.IPNet); ok && ipnet.IP.To4() != nil {
			return ipnet.IP.String(), nil
		}
	}
	return "", fmt.Errorf("the network interface %s has no IPv4 address", name)
}
