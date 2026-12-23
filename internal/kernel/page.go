package kernel

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"
)

// The results that a page of the kind annotate hands in. PageNone means
// that the page was closed with no decision.
const (
	PageApprove  = "approve"
	PageFeedback = "feedback"
	PageNone     = "none"
)

// pagePort is the port on which a page function serves its page, inside
// its container.
const pagePort = 8080

// PageRequest is one call of a page function, by the contract of the kind
// annotate (ADR 0009).
type PageRequest struct {
	Module   string // the module's folder or remote reference
	Function string // the page function
	Artifact string // the file of the artifact to show
	Name     string // the artifact's name in the run, such as plan.md
	// Comments is the content of the file of --comments, the marked
	// comments to show again, as {"records": [...]}. With none, the page
	// gets no --comments.
	Comments []byte
}

// PageResult is the one result that a page hands in. Records are in the
// record format of the feedback store, and the caller checks them.
type PageResult struct {
	Result  string            `json:"result"`
	Comment string            `json:"comment"`
	Records []json.RawMessage `json:"records"`
}

// Page is a page that runs as a Dagger service, with the listener that takes
// its result. Close stops both. A page never outlives the command that
// opened it (ADR 0010).
type Page struct {
	Addr string // where the person's browser reaches the page, 127.0.0.1:<port>

	function string
	listener *pageListener
	dir      string
	cancel   context.CancelFunc
	exited   chan struct{}
	err      error // why the Dagger command ended; set before exited is closed
	stderr   *tail
	leave    *engineLeave
	once     sync.Once
}

// OpenPage starts the listener with a token of its own, then the page
// function with `up --ports <host port>:8080`, and returns when the page's
// port answers. The page gets no model key and no --allow-llm flag. A command
// that ends before the port answers fails the call with what it printed.
func (d Dagger) OpenPage(ctx context.Context, req PageRequest) (*Page, error) {
	artifact, err := filepath.Abs(req.Artifact)
	if err != nil {
		return nil, err
	}
	l, err := startPageListener()
	if err != nil {
		return nil, err
	}
	p := &Page{function: req.Function, listener: l, exited: make(chan struct{}), stderr: &tail{max: 4096}}
	if p.leave, err = d.Closed.begin(ctx, pageCaller); err != nil {
		p.Close()
		return nil, err
	}
	ctx = p.leave.context(ctx)
	// The module of a page may fetch the program of its page.
	err = p.leave.fetch(true)
	if err == nil {
		err = p.start(ctx, d, req, artifact)
	}
	if err == nil {
		err = p.waitForPort(ctx)
	}
	if err == nil {
		err = p.leave.fetch(false)
	}
	if err != nil {
		err = p.leave.why(err)
		p.Close()
		return nil, err
	}
	return p, nil
}

func (p *Page) start(ctx context.Context, d Dagger, req PageRequest, artifact string) error {
	host, err := freePort()
	if err != nil {
		return err
	}
	p.Addr = net.JoinHostPort("127.0.0.1", strconv.Itoa(host))
	// The command runs in a folder of its own with no .env file, as a step
	// does (see call).
	if p.dir, err = os.MkdirTemp("", "loom-page-*"); err != nil {
		return err
	}
	if err := d.build(ctx, p.dir, p.leave, req.Module); err != nil {
		return err
	}
	callback := strconv.Itoa(p.listener.port)
	args := []string{
		"--artifact", artifact,
		"--name", req.Name,
		"--callback", "tcp://127.0.0.1:" + callback,
		"--callback-port", callback,
		"--token", p.listener.token,
	}
	if len(req.Comments) > 0 {
		comments := filepath.Join(p.dir, "comments.json")
		if err := os.WriteFile(comments, req.Comments, 0o600); err != nil {
			return err
		}
		args = append(args, "--comments", comments)
	}
	args = append(args, "up", "--ports", fmt.Sprintf("%d:%d", host, pagePort))
	cmdCtx, cancel := context.WithCancel(ctx)
	p.cancel = cancel
	cmd, err := d.command(cmdCtx, p.dir, p.leave.environ(modelEnv(withoutCredentials(os.Environ()), ""), false), req.Module, req.Function, args...)
	if err != nil {
		return err
	}
	cmd.Stderr = p.stderr

	// Pdeathsig follows the thread that started the child, so the goroutine
	// that starts the page keeps its thread until the page has ended.
	started := make(chan error, 1)
	go func() {
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()
		if err := cmd.Start(); err != nil {
			started <- err
			return
		}
		started <- nil
		p.err = cmd.Wait()
		close(p.exited)
	}()
	if err := <-started; err != nil {
		close(p.exited)
		return fmt.Errorf("dagger api call %s: %w", req.Function, err)
	}
	return nil
}

// waitForPort waits until the page's port answers, with no time limit: the
// first start of a page builds its module.
func (p *Page) waitForPort(ctx context.Context) error {
	tick := time.NewTicker(100 * time.Millisecond)
	defer tick.Stop()
	for {
		if c, err := net.DialTimeout("tcp", p.Addr, time.Second); err == nil {
			c.Close()
			return nil
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-p.exited:
			return p.ended()
		case <-tick.C:
		}
	}
}

// ended is the error of a page whose Dagger command ended on its own.
func (p *Page) ended() error {
	return p.leave.why(p.endedWith())
}

func (p *Page) endedWith() error {
	return fmt.Errorf("dagger api call %s: the page ended before it handed in a result: %v: %s",
		p.function, p.err, strings.TrimSpace(p.stderr.String()))
}

// Result waits for the page's one result with the page's token, with no time
// limit. A post with another token is answered with 403 and is not
// returned. Result fails when ctx ends or when the page ends first.
func (p *Page) Result(ctx context.Context) (PageResult, error) {
	select {
	case r := <-p.listener.results:
		return r, nil
	case <-ctx.Done():
		return PageResult{}, ctx.Err()
	case <-p.exited:
		select {
		case r := <-p.listener.results:
			return r, nil
		default:
			return PageResult{}, p.ended()
		}
	}
}

// Close stops the page by ending the process group of its Dagger command,
// then the listener. It may be called more than once.
func (p *Page) Close() {
	p.once.Do(func() {
		if p.cancel != nil {
			p.cancel()
			<-p.exited
		}
		p.leave.end() //nolint:errcheck // a page is not worth less for it
		p.listener.close()
		if p.dir != "" {
			os.RemoveAll(p.dir)
		}
	})
}

// pageListener takes the result of one page on 127.0.0.1. Its token lives
// only in memory (design.md, A6).
type pageListener struct {
	port    int
	token   string
	srv     *http.Server
	results chan PageResult // holds the one result; the listener sends on it once

	mu    sync.Mutex
	taken bool // whether the listener has taken a result
}

func startPageListener() (*pageListener, error) {
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return nil, err
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, fmt.Errorf("the listener of the page: %w", err)
	}
	l := &pageListener{
		port:    ln.Addr().(*net.TCPAddr).Port,
		token:   hex.EncodeToString(raw),
		results: make(chan PageResult, 1),
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/result", l.handle)
	l.srv = &http.Server{Handler: mux, ReadHeaderTimeout: 10 * time.Second}
	go l.srv.Serve(ln)
	return l, nil
}

// handle takes one post of a result. It answers 405 to a request that is
// not a POST, 400 to a body that is not JSON and 403 to a wrong token, and
// none of these counts as the result. It takes the first result with the
// right token and answers 409 to every later one, whether or not the kernel
// has read the first. It stores nothing: the command that opened the page
// checks and saves the result.
func (l *pageListener) handle(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "a result is sent with POST", http.StatusMethodNotAllowed)
		return
	}
	var body struct {
		Token string `json:"token"`
		PageResult
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16<<20)).Decode(&body); err != nil {
		http.Error(w, "the result is not JSON: "+err.Error(), http.StatusBadRequest)
		return
	}
	if subtle.ConstantTimeCompare([]byte(body.Token), []byte(l.token)) != 1 {
		http.Error(w, "wrong token", http.StatusForbidden)
		return
	}
	l.mu.Lock()
	taken := l.taken
	l.taken = true
	l.mu.Unlock()
	if taken {
		http.Error(w, "the page has already handed in its result", http.StatusConflict)
		return
	}
	// The channel has room for one result, and only the first result
	// reaches this send, so it never blocks.
	l.results <- body.PageResult
	fmt.Fprintln(w, "received")
}

func (l *pageListener) close() { l.srv.Close() }

// freePort asks the system for a port that is free on every interface,
// because the page's port listens on all of them (ADR 0010).
func freePort() (int, error) {
	ln, err := net.Listen("tcp", ":0")
	if err != nil {
		return 0, err
	}
	defer ln.Close()
	return ln.Addr().(*net.TCPAddr).Port, nil
}
