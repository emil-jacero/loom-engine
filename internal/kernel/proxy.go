package kernel

import (
	"bufio"
	"bytes"
	"cmp"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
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
// an entry before the call goes out, and one when its reply has ended or the
// call has failed, with the status of its end (ADR 0021).
type ModelProxy struct {
	upstream *url.URL
	client   *http.Client
	listener net.Listener
	address  string // where the engine reaches the listener
	server   *http.Server
	calls    CallJournal // nil records nothing

	mu       sync.Mutex
	launches map[string]*ProxyLaunch
	gateway  *Gateway // nil when no gateway shares the listener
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

	calls      sync.WaitGroup // the launch's calls that are passing through
	unrecorded error          // the first end entry that could not be written
	earlier    []callParts    // the launch's calls so far, for CallSince
}

const (
	defaultUpstream = "https://api.anthropic.com"
	bridgeInterface = "docker0"
)

// maxModelBody is the most bytes of a request or a reply body that the
// proxy reads. A variable, so that a test can lower it.
var maxModelBody int64 = 256 << 20

// StartModelProxy listens on an address that the Dagger engine can reach and
// passes calls on to upstream. An empty listen address means the Docker
// bridge, where a local engine runs. An empty upstream means the Anthropic
// API. calls is where the proxy records each model call; nil records none.
func StartModelProxy(listen, upstream string, calls CallJournal) (*ModelProxy, error) {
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
	p, err := newModelProxy(ln, ln.Addr().String(), upstream, calls)
	if err != nil {
		ln.Close()
	}
	return p, err
}

// newModelProxy serves the listener, which the engine reaches at address.
func newModelProxy(ln net.Listener, address, upstream string, calls CallJournal) (*ModelProxy, error) {
	if upstream == "" {
		upstream = defaultUpstream
	}
	up, err := url.Parse(upstream)
	if err != nil || up.Host == "" {
		return nil, fmt.Errorf("model proxy: %q is not the address of a model API", upstream)
	}
	p := &ModelProxy{
		upstream: up,
		client:   &http.Client{}, // no time limit: a reply can stream for minutes
		listener: ln,
		address:  address,
		calls:    calls,
		launches: map[string]*ProxyLaunch{},
	}
	p.server = &http.Server{Handler: p, ReadHeaderTimeout: 30 * time.Second}
	go p.server.Serve(ln) //nolint:errcheck // it returns when Close is called
	return p, nil
}

// Serve has the proxy hand the calls to the outside that reach its listener
// to the gateway. So a step has one place to reach, with an address of its
// own for each door. Call it before the first launch.
func (p *ModelProxy) Serve(g *Gateway) {
	g.address = p.address
	p.mu.Lock()
	defer p.mu.Unlock()
	p.gateway = g
}

// Gateway returns the gateway that shares the listener, or nil.
func (p *ModelProxy) Gateway() *Gateway {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.gateway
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
	l.URL = "http://" + p.address + "/launch/" + l.token
	p.mu.Lock()
	p.launches[l.token] = l
	p.mu.Unlock()
	return l, nil
}

// Close ends the launch's address. It returns the tool that the model called
// without leave, or "" when there was none. Calls that are still passing
// through go on to their end; Unrecorded waits for them.
func (l *ProxyLaunch) Close() string {
	l.proxy.mu.Lock()
	defer l.proxy.mu.Unlock()
	delete(l.proxy.launches, l.token)
	return l.refused
}

// Unrecorded waits for the launch's calls that are still passing through,
// and returns an error that names the first call whose end entry could not
// be written, or nil when each was written. Call it after Close, so no new
// call of the launch starts.
func (l *ProxyLaunch) Unrecorded() error {
	l.calls.Wait()
	l.proxy.mu.Lock()
	defer l.proxy.mu.Unlock()
	return l.unrecorded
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

// ServeHTTP handles one model call of a launch, or hands a call to the
// outside to the gateway.
func (p *ModelProxy) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if g := p.Gateway(); g != nil && g.handles(r) {
		g.ServeHTTP(w, r)
		return
	}
	token, path, _ := strings.Cut(strings.TrimPrefix(r.URL.Path, "/launch/"), "/")
	p.mu.Lock()
	l := p.launches[token]
	if l != nil {
		// Under the lock, so the call is counted before Close can end the
		// launch and Unrecorded can wait for it.
		l.calls.Add(1)
		defer l.calls.Done()
	}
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
	call, err := p.recordStart(l, body, r.Header)
	if err != nil {
		apiError(w, http.StatusInternalServerError, "api_error", "loom: the model call could not be recorded: "+err.Error())
		return
	}
	started := time.Now()

	out, err := http.NewRequestWithContext(r.Context(), http.MethodPost, p.upstream.JoinPath(path).String(), bytes.NewReader(body))
	if err != nil {
		apiError(w, http.StatusInternalServerError, "api_error", "loom: "+err.Error())
		p.recordEnd(l, call, started, ModelCallEnd{Status: CallError, Error: short(err.Error())}, nil)
		return
	}
	out.URL.RawQuery = r.URL.RawQuery
	copyHeader(out.Header, r.Header)
	// Go asks for gzip itself and decodes it, so the proxy can read the reply.
	out.Header.Del("Accept-Encoding")
	resp, err := p.client.Do(out)
	if err != nil {
		apiError(w, http.StatusBadGateway, "api_error", "loom: the model API could not be reached: "+err.Error())
		p.recordEnd(l, call, started, ModelCallEnd{Status: CallError, Error: short("the model API could not be reached: " + err.Error())}, nil)
		return
	}
	defer resp.Body.Close()

	copyHeader(w.Header(), resp.Header)
	w.Header().Del("Content-Length")
	w.Header().Del("Content-Encoding")
	if strings.HasPrefix(resp.Header.Get("Content-Type"), "text/event-stream") {
		end, arrived, abort := p.stream(w, resp, l)
		fromResponse(&end, resp)
		p.recordEnd(l, call, started, end, arrived)
		if abort {
			// The engine must see that the reply did not end well.
			panic(http.ErrAbortHandler)
		}
		return
	}

	// One byte past the cap tells a reply past it from one of the cap.
	reply, err := io.ReadAll(io.LimitReader(resp.Body, maxModelBody+1))
	past := int64(len(reply)) > maxModelBody
	if past {
		reply = reply[:maxModelBody]
	}
	end := readReply(reply)
	if err == nil && len(end.Thinking)+len(end.Text)+len(end.ToolCalls) > 0 {
		end.firstWord = time.Now() // a reply in one piece comes with all its words
	}
	fromResponse(&end, resp)
	if err != nil {
		apiError(w, http.StatusBadGateway, "api_error", "loom: the reply could not be read: "+err.Error())
		end.Status, end.Error = CallError, short("the reply could not be read: "+err.Error())
		p.recordEnd(l, call, started, end, reply)
		return
	}
	if past {
		// As for a stream: the engine gets the bytes within the cap, and
		// then sees that the reply did not end well.
		w.WriteHeader(resp.StatusCode)
		w.Write(reply)                        //nolint:errcheck // the reply is broken off either way
		http.NewResponseController(w).Flush() //nolint:errcheck
		end.Status, end.Error = CallError, pastCap()
		p.recordEnd(l, call, started, end, reply)
		panic(http.ErrAbortHandler)
	}
	if tool := calledInMessage(reply, l.keep); tool != "" {
		l.refuse(tool)
		apiError(w, http.StatusBadRequest, "invalid_request_error", "loom: "+refusal(tool))
		end.Status, end.RefusedTool = CallRefused, tool
		p.recordEnd(l, call, started, end, reply)
		return
	}
	w.WriteHeader(resp.StatusCode)
	w.Write(reply) //nolint:errcheck // the engine has gone away
	end.Status = CallOK
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		end.Status, end.Error = CallError, replyError(reply, resp.StatusCode)
	}
	p.recordEnd(l, call, started, end, reply)
}

// recordStart writes the start entry of a model call with its request body,
// and returns what that entry holds, with the id of the call and the call
// that it goes on from. With no journal it records nothing and returns a
// start with no id.
func (p *ModelProxy) recordStart(l *ProxyLaunch, body []byte, header http.Header) (startedCall, error) {
	if p.calls == nil {
		return startedCall{}, nil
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
			parts := partsOf(start.Call, body, header)
			p.mu.Lock()
			defer p.mu.Unlock()
			since := parts.since(l.earlier)
			l.earlier = append(l.earlier, parts)
			return startedCall{ModelCallStart: start, since: since}, nil
		}
		if !errors.Is(err, ErrCallTaken) {
			return startedCall{}, err
		}
	}
	return startedCall{}, err
}

// startedCall is a model call whose start entry is written.
type startedCall struct {
	ModelCallStart
	since CallSince
}

// recordEnd writes the end entry of a model call, however the call ended,
// with the reply body as it arrived from the model API (nil when none
// arrived). The end entry names the call and the model of its start entry.
// An end entry that cannot be written marks the launch failed, so the
// kernel launches the step again. With no journal, call has no id and it
// records nothing.
func (p *ModelProxy) recordEnd(l *ProxyLaunch, call startedCall, started time.Time, end ModelCallEnd, reply []byte) {
	if call.Call == "" {
		return
	}
	end.Run, end.Step, end.Call, end.Model = l.run, l.step, call.Call, call.Model
	end.DurationMS = time.Since(started).Milliseconds()
	if !end.firstWord.IsZero() {
		ms := end.firstWord.Sub(started).Milliseconds()
		end.FirstWordMS = &ms
	}
	end.Since = call.since
	// The model that answered is the one that is paid for.
	end.Prices = knownPrices.of(cmp.Or(end.answered, call.Model))
	if err := p.calls.CallEnd(end, reply); err != nil {
		p.mu.Lock()
		defer p.mu.Unlock()
		if l.unrecorded == nil {
			l.unrecorded = fmt.Errorf("the end entry of model call %s could not be written: %w", call.Call, err)
		}
	}
}

// fromResponse takes the HTTP status and the request id of a reply.
func fromResponse(end *ModelCallEnd, resp *http.Response) {
	end.HTTPStatus = resp.StatusCode
	end.RequestID = resp.Header.Get("request-id")
}

// newCallID returns a short random id such as c-3fa91c.
func newCallID() string {
	b := make([]byte, 3)
	rand.Read(b) // never fails (crypto/rand)
	return "c-" + hex.EncodeToString(b)
}

// replyBlock is one content block of a reply. A redacted thinking block
// keeps only its type: its data is never read.
type replyBlock struct {
	Type     string          `json:"type"`
	Thinking string          `json:"thinking"`
	Text     string          `json:"text"`
	ID       string          `json:"id"`
	Name     string          `json:"name"`
	Input    json.RawMessage `json:"input"`
}

// readReply puts the content of a JSON reply into thinking, text and tool
// calls, with its stop reason and usage.
func readReply(reply []byte) ModelCallEnd {
	var m struct {
		Model      string          `json:"model"`
		Content    []replyBlock    `json:"content"`
		StopReason string          `json:"stop_reason"`
		Usage      json.RawMessage `json:"usage"`
	}
	var end ModelCallEnd
	if json.Unmarshal(reply, &m) != nil {
		return end
	}
	end.StopReason, end.Usage, end.answered = m.StopReason, m.Usage, m.Model
	end.addContent(m.Content)
	return end
}

// addContent puts content blocks into thinking, text and tool calls, in
// their order.
func (end *ModelCallEnd) addContent(blocks []replyBlock) {
	for _, b := range blocks {
		switch b.Type {
		case "thinking":
			end.Thinking = append(end.Thinking, Thinking{Text: b.Thinking})
		case "redacted_thinking":
			end.Thinking = append(end.Thinking, Thinking{Redacted: true})
		case "text":
			end.Text = append(end.Text, b.Text)
		case "tool_use":
			end.ToolCalls = append(end.ToolCalls, ToolCall{ID: b.ID, Name: b.Name, Input: b.Input})
		}
	}
}

// replyError is the short error text of an error reply: the type and the
// message of its error, or its HTTP status.
func replyError(reply []byte, status int) string {
	var e struct {
		Error struct {
			Type    string `json:"type"`
			Message string `json:"message"`
		} `json:"error"`
	}
	if json.Unmarshal(reply, &e) == nil && e.Error.Message != "" {
		return short(e.Error.Type + ": " + e.Error.Message)
	}
	return fmt.Sprintf("the model API answered with HTTP %d", status)
}

// short cuts an error text to at most 200 bytes, on a rune boundary.
func short(text string) string {
	const most = 200
	if len(text) <= most {
		return text
	}
	cut := most
	for cut > 0 && !utf8.RuneStart(text[cut]) {
		cut--
	}
	return text[:cut] + "..."
}

// stream passes a streamed reply on, one event at a time, and puts its
// events together into the end entry of the call. An event that starts a
// call to a tool the step does not allow is not passed on: the reply ends
// there with an error, so Dagger never runs the tool. It returns the end
// entry with its status, the bytes that arrived from the model API, and
// whether the reply to the engine must be broken off.
//
// A stream reaches the engine only up to maxModelBody bytes. A stream past
// the cap is passed on to its first maxModelBody bytes, the event where the
// cap falls cut there, and then broken off. An event cut short is never
// dispatched by the engine, so the end entry holds only the events before
// it, and its status is error. So the stored reply and the end entry hold
// what the step got, and no buffer of the proxy grows past the cap.
func (p *ModelProxy) stream(w http.ResponseWriter, resp *http.Response, l *ProxyLaunch) (ModelCallEnd, []byte, bool) {
	w.WriteHeader(resp.StatusCode)
	flush := http.NewResponseController(w).Flush
	in := bufio.NewReader(resp.Body)
	var parsed streamReply
	var arrived bytes.Buffer
	var event []byte
	for {
		line, err := readLine(in, maxModelBody-int64(arrived.Len()))
		arrived.Write(line) //nolint:errcheck // a bytes.Buffer never fails
		event = append(event, line...)
		if errors.Is(err, errPastCap) {
			// The engine gets the bytes within the cap, and then sees that
			// the reply did not end well.
			w.Write(event) //nolint:errcheck // the reply is broken off either way
			flush()        //nolint:errcheck
			end := parsed.end()
			end.Status, end.Error = CallError, pastCap()
			return end, arrived.Bytes(), true
		}
		if blank := len(bytes.TrimRight(line, "\r\n")) == 0; blank || err != nil {
			parsed.add(event)
			if tool := calledInEvent(event, l.keep); tool != "" {
				l.refuse(tool)
				msg, _ := json.Marshal(apiErrorBody("invalid_request_error", "loom: "+refusal(tool)))
				fmt.Fprintf(w, "event: error\ndata: %s\n\n", msg)
				flush() //nolint:errcheck
				end := parsed.end()
				end.Status, end.RefusedTool = CallRefused, tool
				return end, arrived.Bytes(), true
			}
			if _, werr := w.Write(event); werr != nil {
				end := parsed.end()
				end.Status, end.Error = CallCut, short("the engine stopped reading the reply: "+werr.Error())
				return end, arrived.Bytes(), false
			}
			flush() //nolint:errcheck
			event = event[:0]
		}
		if errors.Is(err, io.EOF) {
			return parsed.finish(resp.StatusCode, nil), arrived.Bytes(), false
		}
		if err != nil {
			// The model API ended the reply early. The engine must see that.
			return parsed.finish(resp.StatusCode, err), arrived.Bytes(), true
		}
	}
}

// errPastCap means that a reply goes on past maxModelBody bytes.
var errPastCap = errors.New("the reply is longer than the cap of the proxy")

// pastCap is the error text of a reply that was broken off at the cap.
func pastCap() string {
	return fmt.Sprintf("the reply is longer than the cap of %d bytes, so it was broken off there", maxModelBody)
}

// readLine reads one line, with its line end, of at most most bytes. When
// more bytes follow within the line or after it, it gives the first most
// bytes and errPastCap. A reply that ends right at most bytes gives its
// last line and io.EOF on the next read, so it is not past the cap.
func readLine(in *bufio.Reader, most int64) ([]byte, error) {
	var line []byte
	for {
		part, err := in.ReadSlice('\n')
		if room := most - int64(len(line)); int64(len(part)) > room {
			return append(line, part[:max(room, 0)]...), errPastCap
		}
		line = append(line, part...)
		if !errors.Is(err, bufio.ErrBufferFull) {
			return line, err
		}
	}
}

// streamReply puts the events of a streamed reply together, as they arrive.
// The stream it reads is at most maxModelBody bytes, so what it keeps is too.
type streamReply struct {
	blocks   []*streamBlock
	at       map[int]*streamBlock // by the index of the event
	usage    map[string]json.RawMessage
	stop     string
	stopped  bool      // message_stop has arrived
	apiError string    // the text of an error event
	model    string    // the model that answers
	first    time.Time // when the first word arrived
}

// streamBlock is one content block of a stream, with the deltas of its tool
// input joined.
type streamBlock struct {
	replyBlock
	input strings.Builder
}

// add reads one server-sent event.
func (s *streamReply) add(event []byte) {
	var data []byte
	for line := range bytes.Lines(event) {
		if rest, ok := bytes.CutPrefix(line, []byte("data:")); ok {
			rest = bytes.TrimPrefix(bytes.TrimRight(rest, "\r\n"), []byte(" "))
			if data != nil {
				data = append(data, '\n')
			}
			data = append(data, rest...)
		}
	}
	if data == nil {
		return
	}
	var e struct {
		Type    string `json:"type"`
		Index   int    `json:"index"`
		Message struct {
			Model string                     `json:"model"`
			Usage map[string]json.RawMessage `json:"usage"`
		} `json:"message"`
		Block replyBlock `json:"content_block"`
		Delta struct {
			Type        string `json:"type"`
			Thinking    string `json:"thinking"`
			Text        string `json:"text"`
			PartialJSON string `json:"partial_json"`
			StopReason  string `json:"stop_reason"`
		} `json:"delta"`
		Usage map[string]json.RawMessage `json:"usage"`
		Error struct {
			Type    string `json:"type"`
			Message string `json:"message"`
		} `json:"error"`
	}
	if json.Unmarshal(data, &e) != nil {
		return
	}
	// The first word is the first piece that says something: a thought, a
	// text, or the name of a tool. A block starts before it has any.
	if d := e.Delta; s.first.IsZero() && (d.Thinking != "" || d.Text != "" || d.PartialJSON != "" ||
		e.Block.Thinking != "" || e.Block.Text != "" || e.Block.Name != "") {
		s.first = time.Now()
	}
	switch e.Type {
	case "message_start":
		s.usage, s.model = e.Message.Usage, e.Message.Model
	case "content_block_start":
		b := &streamBlock{replyBlock: e.Block}
		if s.at == nil {
			s.at = map[int]*streamBlock{}
		}
		s.at[e.Index] = b
		s.blocks = append(s.blocks, b)
	case "content_block_delta":
		b := s.at[e.Index]
		if b == nil {
			return
		}
		switch e.Delta.Type {
		case "thinking_delta":
			b.Thinking += e.Delta.Thinking
		case "text_delta":
			b.Text += e.Delta.Text
		case "input_json_delta":
			b.input.WriteString(e.Delta.PartialJSON)
		}
	case "message_delta":
		s.stop = e.Delta.StopReason
		// The usage of message_delta is laid over that of message_start.
		if s.usage == nil && len(e.Usage) > 0 {
			s.usage = map[string]json.RawMessage{}
		}
		for k, v := range e.Usage {
			s.usage[k] = v
		}
	case "message_stop":
		s.stopped = true
	case "error":
		s.apiError = short(e.Error.Type + ": " + e.Error.Message)
	}
}

// end gives the end entry of what has arrived so far, with no status.
func (s *streamReply) end() ModelCallEnd {
	var end ModelCallEnd
	end.StopReason, end.answered, end.firstWord = s.stop, s.model, s.first
	if s.usage != nil {
		end.Usage, _ = json.Marshal(s.usage)
	}
	blocks := make([]replyBlock, 0, len(s.blocks))
	for _, b := range s.blocks {
		block := b.replyBlock
		if joined := b.input.String(); joined != "" {
			if json.Valid([]byte(joined)) {
				block.Input = json.RawMessage(joined)
			} else {
				// The input of a cut stream may be part of a JSON text.
				block.Input, _ = json.Marshal(joined)
			}
		}
		blocks = append(blocks, block)
	}
	end.addContent(blocks)
	return end
}

// finish gives the end entry of a stream that has ended, with its status:
// error for an error event or an error status, ok after message_stop, and
// cut for a stream that ended before it. readErr is the error that broke
// the stream off, if one did.
func (s *streamReply) finish(status int, readErr error) ModelCallEnd {
	end := s.end()
	switch {
	case s.apiError != "":
		end.Status, end.Error = CallError, s.apiError
	case status < 200 || status > 299:
		end.Status, end.Error = CallError, fmt.Sprintf("the model API answered with HTTP %d", status)
	case s.stopped:
		end.Status = CallOK
	case readErr != nil:
		end.Status, end.Error = CallCut, short("the stream broke off before message_stop: "+readErr.Error())
	default:
		end.Status, end.Error = CallCut, "the stream ended before message_stop"
	}
	return end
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
