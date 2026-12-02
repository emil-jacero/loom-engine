package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"
)

// The tests of loom open point LOOM_DAGGER at this test binary. The kernel
// calls it as it calls dagger, `<bin> api call --silent -m MODULE FUNCTION
// ...`, and TestMain sends such a call to the stand-in below. Every other
// run of the binary runs the tests.
func TestMain(m *testing.M) {
	if len(os.Args) > 1 && os.Args[1] == "api" {
		os.Exit(fakeDagger(os.Args[1:]))
	}
	os.Exit(m.Run())
}

// fakeScriptEnv names the file of the stand-in for dagger that answers a
// workflow module from files (internal/kernel/testdata/fake-dagger.sh).
// remotePageRefEnv and remotePageDirEnv let a unit test map a remote Git
// annotate reference to a local temp folder holding page.json with no network.
const (
	fakeScriptEnv    = "LOOM_TEST_FAKE_DAGGER_SH"
	remotePageRefEnv = "LOOM_TEST_REMOTE_PAGE_REF"
	remotePageDirEnv = "LOOM_TEST_REMOTE_PAGE_DIR"
)

// fakeDagger answers one call of the kernel by the folder of its module:
//   - a folder with page.json is a fake page (fakePage);
//   - a folder with workflow.json is a workflow module that answers from
//     files, through fake-dagger.sh. A file FUNCTION.module in that folder
//     hands the calls of that one function to the real dagger: the file
//     holds the folder of a real module, and the real dagger runs the call
//     on that module, with the kernel's own arguments. FUNCTION is the name
//     as the kernel writes it in the call, with a hyphen for each
//     underscore. The call is logged in calls.log, as fake-dagger.sh logs
//     its calls;
//   - any other folder is a real module, and the real dagger runs the call
//     with the kernel's own arguments, in the kernel's process group.
func fakeDagger(args []string) int {
	at, module, function, rest := 0, "", "", []string(nil)
	for i := 0; i+2 < len(args); i++ {
		if args[i] == "-m" {
			at, module, function, rest = i+1, args[i+1], args[i+2], args[i+3:]
			break
		}
	}
	if module == "" {
		fmt.Fprintln(os.Stderr, "fake dagger: no -m MODULE FUNCTION in", args)
		return 2
	}
	if remoteRef := os.Getenv(remotePageRefEnv); remoteRef != "" && module == remoteRef {
		return fakePage(os.Getenv(remotePageDirEnv), function, args, rest)
	}
	if _, err := os.Stat(filepath.Join(module, "page.json")); err == nil {
		return fakePage(module, function, args, rest)
	}
	_, hasWorkflow := os.Stat(filepath.Join(module, "workflow.json"))
	_, hasRun := os.Stat(filepath.Join(module, "run.json"))
	if hasWorkflow == nil || hasRun == nil {
		if real, err := os.ReadFile(filepath.Join(module, function+".module")); err == nil {
			logCall(module, function, rest)
			handed := slices.Clone(args)
			handed[at] = strings.TrimSpace(string(real))
			return realDagger(handed)
		}
		script := os.Getenv(fakeScriptEnv)
		if script == "" {
			fmt.Fprintln(os.Stderr, "fake dagger:", fakeScriptEnv, "is not set")
			return 2
		}
		err := syscall.Exec("/bin/sh", append([]string{"sh", script}, args...), os.Environ())
		fmt.Fprintln(os.Stderr, "fake dagger:", err)
		return 2
	}
	return realDagger(args)
}

// realDagger hands a call to the dagger on the PATH, in this process, so
// the call stays in the kernel's process group.
func realDagger(args []string) int {
	real, err := exec.LookPath("dagger")
	if err == nil {
		err = syscall.Exec(real, append([]string{real}, args...), os.Environ())
	}
	fmt.Fprintln(os.Stderr, "fake dagger: the real dagger:", err)
	return 2
}

// logCall appends one call to calls.log in the folder of a module that
// answers from files: the function and then its arguments, on one line.
func logCall(module, function string, args []string) {
	f, err := os.OpenFile(filepath.Join(module, "calls.log"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return
	}
	defer f.Close()
	fmt.Fprintln(f, strings.Join(append([]string{function}, args...), " "))
}

// pageCall is what the kernel handed a page, by the contract of the kind
// annotate (design.md, A16). The fake page appends one line of it to
// page-calls.jsonl in its module folder for each call.
type pageCall struct {
	Function        string   `json:"function"`
	Args            []string `json:"args"`
	DaggerArgs      []string `json:"dagger_args,omitempty"`
	Artifact        string   `json:"artifact"`
	ArtifactContent string   `json:"artifact_content"`
	Name            string   `json:"name"`
	Callback        string   `json:"callback"`
	CallbackPort    string   `json:"callback_port"`
	Token           string   `json:"token"`
	// Comments is the file of --comments, the marked comments to show
	// again, and CommentsContent is what it held when the page started.
	Comments        string `json:"comments,omitempty"`
	CommentsContent string `json:"comments_content,omitempty"`
	Up              bool   `json:"up"`
	Ports           string `json:"ports"`
}

// HostPort is the host side of `up --ports <host>:<container>`.
func (c pageCall) HostPort() string {
	host, _, _ := strings.Cut(c.Ports, ":")
	return host
}

// pagePost is one result that a fake page sends. An empty token means the
// page's own token.
type pagePost struct {
	Token string          `json:"token,omitempty"`
	Body  json.RawMessage `json:"body"`
	// Raw, when set, is sent as the body as it is, with no token: a body
	// that is not JSON. Method, when set, is the method of the request in
	// place of POST.
	Raw    string `json:"raw,omitempty"`
	Method string `json:"method,omitempty"`
}

// postRecord is what the listener answered to one post, in page-posts.jsonl.
type postRecord struct {
	Status int    `json:"status"`
	Error  string `json:"error,omitempty"`
}

// fakePage keeps the contract of the kind annotate with no Dagger. It
// records its arguments, serves on the host port that `up --ports` names,
// and posts the results of page.json to the kernel's listener, each with the
// page's token unless the post names another. Then it stays up, as a page
// does, until the kernel ends it. It ends itself after a minute, so a page
// that the kernel never stops does not outlive the test run.
func fakePage(module, function string, allArgs, args []string) int {
	call := pageCall{Function: function, Args: args, DaggerArgs: allArgs}
	for i := 0; i < len(args); i++ {
		a := args[i]
		if a == "up" {
			call.Up = true
			continue
		}
		if !strings.HasPrefix(a, "--") {
			continue
		}
		name, value, inline := strings.Cut(strings.TrimPrefix(a, "--"), "=")
		if !inline && i+1 < len(args) {
			i++
			value = args[i]
		}
		switch {
		case name == "ports" && call.Up:
			call.Ports = value
		case name == "artifact":
			call.Artifact = value
		case name == "name":
			call.Name = value
		case name == "callback":
			call.Callback = value
		case name == "callback-port":
			call.CallbackPort = value
		case name == "token":
			call.Token = value
		case name == "comments":
			call.Comments = value
		}
	}
	if call.Artifact != "" {
		content, _ := os.ReadFile(call.Artifact)
		call.ArtifactContent = string(content)
	}
	if call.Comments != "" {
		content, _ := os.ReadFile(call.Comments)
		call.CommentsContent = string(content)
	}
	appendLine(filepath.Join(module, "page-calls.jsonl"), call)

	var config struct {
		Posts []pagePost `json:"posts"`
	}
	raw, err := os.ReadFile(filepath.Join(module, "page.json"))
	if err == nil {
		err = json.Unmarshal(raw, &config)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "fake page: page.json:", err)
		return 2
	}

	ln, err := net.Listen("tcp", "127.0.0.1:"+call.HostPort())
	if err != nil {
		fmt.Fprintln(os.Stderr, "fake page: listen:", err)
		return 3
	}
	first := make(chan struct{})
	var once sync.Once
	srv := &http.Server{
		Handler: http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { fmt.Fprintln(w, "the fake page") }),
		ConnState: func(net.Conn, http.ConnState) {
			once.Do(func() { close(first) })
		},
	}
	go srv.Serve(ln)

	// The kernel prints the address when the port answers. The fake page
	// waits for that first knock, or two seconds, before it posts.
	select {
	case <-first:
	case <-time.After(2 * time.Second):
	}
	for _, p := range config.Posts {
		appendLine(filepath.Join(module, "page-posts.jsonl"), post(call, p))
	}
	time.Sleep(time.Minute)
	return 0
}

func post(call pageCall, p pagePost) postRecord {
	if p.Raw != "" || p.Method != "" {
		return send(call, p.Method, []byte(p.Raw))
	}
	var body map[string]any
	if err := json.Unmarshal(p.Body, &body); err != nil {
		return postRecord{Error: "the body of the post: " + err.Error()}
	}
	body["token"] = call.Token
	if p.Token != "" {
		body["token"] = p.Token
	}
	data, err := json.Marshal(body)
	if err != nil {
		return postRecord{Error: err.Error()}
	}
	return send(call, http.MethodPost, data)
}

// send sends one request to the kernel's listener. An empty method is POST.
func send(call pageCall, method string, data []byte) postRecord {
	if method == "" {
		method = http.MethodPost
	}
	req, err := http.NewRequest(method, "http://127.0.0.1:"+call.CallbackPort+"/result", bytes.NewReader(data))
	if err != nil {
		return postRecord{Error: err.Error()}
	}
	req.Header.Set("Content-Type", "application/json")
	client := http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return postRecord{Error: err.Error()}
	}
	resp.Body.Close()
	return postRecord{Status: resp.StatusCode}
}

func appendLine(path string, v any) {
	data, err := json.Marshal(v)
	if err != nil {
		return
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return
	}
	defer f.Close()
	f.Write(append(data, '\n'))
}

// readLines reads a file of JSON lines that a fake page wrote. A file that
// is not there holds no line.
func readLines[T any](t *testing.T, path string) []T {
	t.Helper()
	f, err := os.Open(path)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var out []T
	s := bufio.NewScanner(f)
	s.Buffer(make([]byte, 1<<20), 1<<20)
	for s.Scan() {
		var v T
		if err := json.Unmarshal(s.Bytes(), &v); err != nil {
			t.Fatalf("%s: %v", path, err)
		}
		out = append(out, v)
	}
	return out
}

// syncBuffer is an output that a test reads while a command still writes it.
type syncBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *syncBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *syncBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}

// answers reports whether something accepts a connection at the address.
func answers(addr string) bool {
	c, err := net.DialTimeout("tcp", addr, time.Second)
	if err != nil {
		return false
	}
	c.Close()
	return true
}
