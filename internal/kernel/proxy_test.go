package kernel

import (
	"bytes"
	"io"
	"net/http"
	"slices"
	"strings"
	"testing"
)

// A request as Dagger sends it: a module's tool, two of Dagger's own, and
// fields the proxy must not touch.
const daggerRequest = `{"model":"claude-opus-5-5","max_tokens":128000,"stream":true,
 "system":[{"type":"text","text":"You are <the> role & more."}],
 "messages":[{"role":"user","content":"hi"}],
 "tools":[{"name":"search","description":"Search.","input_schema":{"type":"object"}},
          {"name":"DangEval","description":"Run Dang.","input_schema":{"type":"object"}},
          {"name":"ReadLogs","description":"Read logs.","input_schema":{"type":"object"}}]}`

func startProxy(t *testing.T, upstream string) *ModelProxy {
	t.Helper()
	p, err := StartModelProxy("127.0.0.1:0", upstream, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { p.Close() })
	return p
}

func open(t *testing.T, p *ModelProxy, builtin ...string) *ProxyLaunch {
	t.Helper()
	l, err := p.Open(builtin, "", "")
	if err != nil {
		t.Fatal(err)
	}
	return l
}

// post sends a model call as the engine does. A reply that the proxy cut
// short gives the part that arrived and an error.
func post(t *testing.T, url, body string) (int, string, error) {
	t.Helper()
	req, err := http.NewRequest(http.MethodPost, url, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("X-Api-Key", "the-key")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return 0, "", err
	}
	defer resp.Body.Close()
	got, err := io.ReadAll(resp.Body)
	return resp.StatusCode, string(got), err
}

func TestTheProxyRemovesDaggersToolsExceptTheStepsOwn(t *testing.T) {
	model := newModelStandIn(t, standInReply{Text: "hello"})
	l := open(t, startProxy(t, model.URL), "ReadLogs")

	status, reply, err := post(t, l.URL+"/v1/messages", daggerRequest)
	if err != nil || status != 200 || !strings.Contains(reply, "hello") {
		t.Fatalf("status %d, error %v, reply %q", status, err, reply)
	}
	got := model.request(t, 0)
	if names := got.tools(t); !slices.Equal(names, []string{"search", "ReadLogs"}) {
		t.Fatalf("the model saw the tools %v, want search and ReadLogs", names)
	}
	if string(got.Body["model"]) != `"claude-opus-5-5"` || !strings.Contains(string(got.Body["system"]), "<the> role & more") {
		t.Fatalf("the proxy changed other fields: model %s, system %s", got.Body["model"], got.Body["system"])
	}
	if got.Header.Get("X-Api-Key") != "the-key" {
		t.Fatal("the key did not reach the model API")
	}
	if tool := l.Close(); tool != "" {
		t.Fatalf("the launch refused %q", tool)
	}
}

func TestAStepWithNoListGetsNoneOfDaggersTools(t *testing.T) {
	model := newModelStandIn(t, standInReply{Text: "hello"})
	l := open(t, startProxy(t, model.URL))
	onlyBuiltin := `{"model":"m","tool_choice":{"type":"auto"},"messages":[],"tools":[{"name":"DangEval"},{"name":"Timeout"}]}`
	if status, _, err := post(t, l.URL+"/v1/messages", onlyBuiltin); err != nil || status != 200 {
		t.Fatalf("status %d, error %v", status, err)
	}
	got := model.request(t, 0)
	if _, ok := got.Body["tools"]; ok {
		t.Fatalf("the request still has tools: %s", got.Body["tools"])
	}
	if _, ok := got.Body["tool_choice"]; ok {
		t.Fatal("the request has a tool choice and no tools")
	}
}

func TestARequestWithoutDaggersToolsPassesUnchanged(t *testing.T) {
	body := []byte(`{"model":"m", "messages":[], "tools":[{"name":"search"},{"name":"submitJson"}]}`)
	got, err := filterTools(body, nil)
	if err != nil || !bytes.Equal(got, body) {
		t.Fatalf("got %s, error %v", got, err)
	}
	if _, err := filterTools([]byte("not json"), nil); err == nil {
		t.Fatal("a request that is not JSON was passed on")
	}
}

func TestOnlyALaunchesOwnAddressReachesTheModel(t *testing.T) {
	model := newModelStandIn(t, standInReply{Text: "hello"})
	p := startProxy(t, model.URL)
	l := open(t, p)
	base := strings.TrimSuffix(l.URL, "/launch/"+l.token)

	for name, url := range map[string]string{
		"an unknown token": base + "/launch/0000/v1/messages",
		"no token":         base + "/v1/messages",
	} {
		if status, _, _ := post(t, url, daggerRequest); status != http.StatusForbidden {
			t.Errorf("%s: status %d, want 403", name, status)
		}
	}
	if status, _, _ := post(t, l.URL+"/v1/models", "{}"); status != http.StatusNotFound {
		t.Errorf("another endpoint: status %d, want 404", status)
	}
	l.Close()
	if status, _, _ := post(t, l.URL+"/v1/messages", daggerRequest); status != http.StatusForbidden {
		t.Errorf("after the launch ended: status %d, want 403", status)
	}
	if n := model.count(); n != 0 {
		t.Fatalf("%d refused calls reached the model API", n)
	}
}

func TestACallToAHiddenToolIsNotPassedOn(t *testing.T) {
	for name, stream := range map[string]string{"streamed": "true", "in one piece": "false"} {
		t.Run(name, func(t *testing.T) {
			model := newModelStandIn(t, standInReply{Tool: "DangEval"})
			l := open(t, startProxy(t, model.URL), "ReadLogs")

			status, reply, err := post(t, l.URL+"/v1/messages", `{"model":"m","stream":`+stream+`,"messages":[]}`)
			if strings.Contains(reply, `"tool_use"`) {
				t.Fatalf("the call reached the engine: %s", reply)
			}
			if err == nil && status == 200 && !strings.Contains(reply, "event: error") {
				t.Fatalf("the engine got a reply with no error: status %d, %q", status, reply)
			}
			if !strings.Contains(reply, "the model called DangEval") {
				t.Fatalf("the error does not name the tool: %q", reply)
			}
			if tool := l.Close(); tool != "DangEval" {
				t.Fatalf("the launch reports %q, want DangEval", tool)
			}
		})
	}
}

func TestACallToAnAllowedToolPasses(t *testing.T) {
	// ReadLogs is on the step's list. search is a module's own tool, which
	// the proxy never refuses.
	for _, tool := range []string{"ReadLogs", "search"} {
		for _, stream := range []string{"true", "false"} {
			model := newModelStandIn(t, standInReply{Tool: tool})
			l := open(t, startProxy(t, model.URL), "ReadLogs")
			status, reply, err := post(t, l.URL+"/v1/messages", `{"model":"m","stream":`+stream+`,"messages":[]}`)
			if err != nil || status != 200 || !strings.Contains(reply, `"name":"`+tool+`"`) {
				t.Fatalf("%s, stream %s: status %d, error %v, reply %q", tool, stream, status, err, reply)
			}
			if refused := l.Close(); refused != "" {
				t.Fatalf("%s: the launch refused %q", tool, refused)
			}
		}
	}
}

func TestDaggersToolsStartWithAnUpperCaseLetter(t *testing.T) {
	for name, want := range map[string]bool{"DangEval": true, "ReadLogs": true, "dangEval": false, "search": false, "submitJson": false, "": false} {
		if got := isBuiltinTool(name); got != want {
			t.Errorf("isBuiltinTool(%q) = %v, want %v", name, got, want)
		}
	}
}
