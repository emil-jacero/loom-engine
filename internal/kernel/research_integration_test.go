//go:build integration

package kernel

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"maps"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
)

// These tests are the boundary of the deep-research workflow with the
// engine. They are here because the model stand-in and the proxy are. The
// replies are canned, so they say nothing about the prompts
// (docs/test-strategy.md).
//
// The workflow is the folder workflows/deep-research (spec
// deep-research-workflow of the change migrate-workflows-to-manifests, slice
// S4). The kernel loads the folder as loom start does. Each agent step runs
// on a standalone step module of its own, ./modules/scope, ./modules/research
// and ./modules/write, through its function run. The outputs and artifacts
// that each test expects are the ones that the functions scope, research and
// write of modules/research gave. Only research binds modules/tools: the
// model of scope and of write sees no tool.

// deepResearchFolder loads the workflow folder workflows/deep-research as
// loom start does. It fails the test when the folder does not load.
func deepResearchFolder(t *testing.T) LoadedWorkflow {
	t.Helper()
	dir, err := filepath.Abs("../../workflows/deep-research")
	if err != nil {
		t.Fatal(err)
	}
	wf, err := LoadWorkflow(dir)
	if err != nil {
		t.Fatalf("the workflow folder workflows/deep-research does not load: %v", err)
	}
	return wf
}

// deepResearchStep returns the agent step with the id of the loaded folder.
// It fails the test when the folder has no such step, or when the step does
// not run on its own step module, workflows/deep-research/modules/<id>.
func deepResearchStep(t *testing.T, wf LoadedWorkflow, id string) Step {
	t.Helper()
	s, ok := wf.Topology.Step(id)
	if !ok {
		t.Fatalf("the deep-research workflow has no step %s: %+v", id, wf.Topology.Steps)
	}
	if want := filepath.Join(wf.Dir, "modules", id); s.Module != want {
		t.Fatalf("the step %s runs on the module %q, want its own step module %s", id, s.Module, want)
	}
	return s
}

// launchResearch launches one step of the workflow folder
// workflows/deep-research on the real engine, as the kernel does: the
// function run of the step's own module, with the stand-in as its model.
func launchResearch(t *testing.T, step, bundle string, replies ...standInReply) (*modelStandIn, Envelope) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	wf := deepResearchFolder(t)
	t.Setenv("ANTHROPIC_API_KEY", "a-key-for-the-stand-in")
	model := newModelStandIn(t, replies...)
	runner := testRunner(t, model.URL, nil)
	if err := runner.SettleBuiltinTools(&wf.Topology); err != nil {
		t.Fatal(err)
	}
	s := deepResearchStep(t, wf, step)
	out, err := runner.Launch(ctx, wf.Dir, s, []byte(bundle), Folders{})
	if err != nil {
		t.Fatalf("the launch of %s failed: %v", step, err)
	}
	env, err := ParseEnvelope(out)
	if err != nil {
		t.Fatal(err)
	}
	return model, env
}

func TestScopeReturnsThePlanItsModelWrote(t *testing.T) {
	// Scenario: A deep-research step module still runs on a local Dagger engine
	// Fails when: the step module scope of workflows/deep-research does not end as done with the plan of the reply.
	// Guard: the rename does not touch the launch of scope.
	plan := `{"angles": [{"question": "What does A cost?", "why": "It is half the request.", "note": "dropped"},
		{"question": "What does B cost?", "why": "It is the other half."}]}`
	model, env := launchResearch(t, "scope", `{"input": {"question": "A or B?"}, "outputs": {}}`,
		standInReply{Text: "```json\n" + plan + "\n```"})

	if env.Outcome != Done {
		t.Fatalf("scope ended as %s: %s", env.Outcome, env.Error)
	}
	want := `[{"question": "What does A cost?", "why": "It is half the request."}, {"question": "What does B cost?", "why": "It is the other half."}]`
	output := members(env.Output)
	if len(output) != 2 || string(output["angles"]) != want {
		t.Fatalf("scope's output is %s, want the angles %s and the question of the gate", env.Output, want)
	}
	var asks struct{ Title, Text string }
	if err := json.Unmarshal(output["asks"], &asks); err != nil || asks.Title != "Is this research plan right?" || !strings.Contains(asks.Text, "2 angles") || !strings.HasSuffix(asks.Text, "The question: A or B?") {
		t.Errorf("the gate asks %s, %v", output["asks"], err)
	}

	// The request is what the real API will get: the baselines' model and
	// effort, no tool at all, and the request inside the prompt.
	got := model.request(t, 0)
	for field, want := range map[string]string{
		"model":         `"claude-opus-5-5"`,
		"max_tokens":    `16000`,
		"thinking":      `{"display":"summarized","type":"adaptive"}`,
		"output_config": `{"effort":"high"}`,
	} {
		if string(got.Body[field]) != want {
			t.Errorf("the request's %s is %s, want %s", field, got.Body[field], want)
		}
	}
	if names := got.tools(t); names != nil {
		t.Errorf("the model saw the tools %v", names)
	}
	if !strings.Contains(string(got.Body["system"]), "You plan the research") {
		t.Errorf("the system prompt is %s", got.Body["system"])
	}
	var prompts []struct{ Content []struct{ Text string } }
	if err := json.Unmarshal(got.Body["messages"], &prompts); err != nil {
		t.Fatal(err)
	}
	if len(prompts) != 1 || !strings.Contains(prompts[0].Content[0].Text, "<request>\nA or B?\n</request>") {
		t.Errorf("the prompt does not hold the request: %s", got.Body["messages"])
	}

	// The conversation is in the envelope: what was asked and what came back.
	if len(env.Conversations) != 1 {
		t.Fatalf("the envelope has %d conversations", len(env.Conversations))
	}
	var conversation struct {
		Model    string `json:"model"`
		Messages []struct {
			Role    string `json:"role"`
			Content []struct{ Kind, Text string }
		} `json:"messages"`
	}
	if err := json.Unmarshal(env.Conversations[0], &conversation); err != nil {
		t.Fatal(err)
	}
	m := conversation.Messages
	if conversation.Model != "claude-opus-5-5" || len(m) != 2 || m[0].Role != "user" || m[1].Role != "assistant" {
		t.Fatalf("the conversation is %s", env.Conversations[0])
	}
	if !strings.Contains(m[0].Content[0].Text, "A or B?") || !strings.Contains(m[1].Content[0].Text, "What does A cost?") {
		t.Fatalf("the conversation is %s", env.Conversations[0])
	}
}

func TestScopeAsksOnceMoreAndThenEndsAsInvalid(t *testing.T) {
	model, env := launchResearch(t, "scope", `{"input": {"question": "A or B?"}, "outputs": {}}`,
		standInReply{Text: "I would rather not plan this."})

	if env.Outcome != Invalid || !strings.Contains(env.Error, "the reply is not JSON") {
		t.Fatalf("scope ended as %s: %s", env.Outcome, env.Error)
	}
	if model.count() != 2 {
		t.Fatalf("the model was called %d times, want 2", model.count())
	}
	if second := string(model.request(t, 1).Body["messages"]); !strings.Contains(second, "did not pass the check") {
		t.Fatalf("the second call does not hold the errors: %s", second)
	}
}

// localWeb is a search service and one page on the Docker bridge, where the
// engine can reach them. It counts the requests for each path.
type localWeb struct {
	*httptest.Server
	mu   sync.Mutex
	gets map[string]int
	key  string // the search key that arrived
}

// localPage has a paragraph of more than 2,000 bytes. Dagger cuts each line of
// a tool result there, so fetch must not return a page as one line.
var localPage = `<html><head><title>Start times</title></head><body>
<p>The sandbox starts in 150 milliseconds on the test machine, says the guide.</p>
<p>` + strings.Repeat("The guide goes on for a while. ", 100) + `</p>
<p>The last line of the page names a zebra.</p></body></html>`

func newLocalWeb(t *testing.T) *localWeb {
	t.Helper()
	ip, err := interfaceAddr(bridgeInterface)
	if err != nil {
		t.Skip(err)
	}
	listener, err := net.Listen("tcp", net.JoinHostPort(ip, "0"))
	if err != nil {
		t.Fatal(err)
	}
	web := &localWeb{gets: map[string]int{}}
	web.Server = httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		web.mu.Lock()
		web.gets[r.URL.Path]++
		web.mu.Unlock()
		switch r.URL.Path {
		case "/search":
			web.mu.Lock()
			web.key = r.Header.Get("X-Subscription-Token")
			web.mu.Unlock()
			w.Header().Set("Content-Type", "application/json")
			fmt.Fprintf(w, `{"web": {"results": [{"title": "Start <strong>times</strong>", "url": %q, "description": "How fast it starts."}]}}`, web.URL+"/page")
		case "/page":
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			fmt.Fprint(w, localPage)
		default:
			http.NotFound(w, r)
		}
	}))
	web.Listener.Close()
	web.Listener = listener
	web.Start()
	t.Cleanup(web.Close)
	return web
}

func (w *localWeb) count(path string) int {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.gets[path]
}

// researchOneAngle runs the research step with one angle. The step's tools use the
// local web, which the runner cannot tell it, so the test makes the call: the
// function run of the step module research, with the secret search_key, as
// Launch passes it, and the options search_url and private_hosts.
func researchOneAngle(t *testing.T, web *localWeb, replies ...standInReply) (*modelStandIn, Envelope) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()
	wf := deepResearchFolder(t)
	step := deepResearchStep(t, wf, "research")
	// The kernel hands the step the search key from BRAVE_API_KEY, as the
	// topology of modules/research declared it.
	if want := map[string]string{"search_key": "BRAVE_API_KEY"}; !maps.Equal(step.Secrets, want) {
		t.Errorf("the step research takes the secrets %v, want %v", step.Secrets, want)
	}
	t.Setenv("ANTHROPIC_API_KEY", "a-key-for-the-stand-in")
	t.Setenv("LOOM_TEST_SEARCH_KEY", "a-search-key")
	model := newModelStandIn(t, replies...)
	runner := testRunner(t, model.URL, nil)
	launch, err := runner.Proxy.Open(nil, "", "")
	if err != nil {
		t.Fatal(err)
	}
	defer launch.Close()
	// The grant of the manifest is for the public web. The web of the test is
	// at an address inside, which only a grant that names it reaches.
	if len(step.Grants) != 1 || !slices.Equal(step.Grants[0].Hosts, []string{"*"}) {
		t.Errorf("the step research has the grants %+v, want one for every host", step.Grants)
	}
	step.Grants = []Grant{{Hosts: []string{strings.TrimPrefix(web.URL, "http://")}}}
	outside, err := runner.openOutside(ctx, step, "", "")
	if err != nil {
		t.Fatal(err)
	}
	defer outside.close() //nolint:errcheck

	dir := t.TempDir()
	leave, err := runner.Closed.begin(ctx, pageCaller)
	if err != nil {
		t.Fatal(err)
	}
	defer leave.end() //nolint:errcheck
	if err := runner.build(ctx, dir, leave, step.Module); err != nil {
		t.Fatal(err)
	}
	bundle := filepath.Join(dir, "bundle.json")
	plan := `{"input": {"question": "How fast does it start?"},
		"outputs": {"scope": {"angles": [{"question": "How fast does the sandbox start?", "why": "It is the request."}]}}}`
	if err := os.WriteFile(bundle, []byte(plan), 0o600); err != nil {
		t.Fatal(err)
	}
	args := append([]string{"--bundle", bundle, "--search-key", "env://LOOM_TEST_SEARCH_KEY", "--search-url", web.URL + "/search", "--private-hosts"}, outside.args...)
	out, err := runner.call(ctx, dir, modelEnv(outside.environ(os.Environ(), step), launch.URL), step.Module, "run", args...)
	if err != nil {
		t.Fatalf("the call of run of the step module research failed: %v", err)
	}
	env, err := ParseEnvelope(out)
	if err != nil {
		t.Fatal(err)
	}
	return model, env
}

func TestResearchRecordsWhatItsToolsFound(t *testing.T) {
	web := newLocalWeb(t)
	findings := fmt.Sprintf(`{"findings": [
		{"claim": "The sandbox starts in 150 ms.", "url": %q, "quote": "starts in 150 milliseconds on the test machine"},
		{"claim": "The sandbox starts in 5 ms.", "url": %q, "quote": "starts in 5 milliseconds on every machine"}],
		"gaps": ["No memory figure."]}`, web.URL+"/page", web.URL+"/page")
	model, env := researchOneAngle(t, web,
		standInReply{Tool: "search", Input: `{"query": "sandbox start time"}`},
		standInReply{Text: "It starts fast [1]."}, // the small model, inside search
		standInReply{Tool: "fetch", Input: fmt.Sprintf(`{"url": %q}`, web.URL+"/page")},
		standInReply{Text: findings}, // the wrong quote goes back once, and comes again
	)
	if env.Outcome != Done {
		t.Fatalf("research ended as %s: %s", env.Outcome, env.Error)
	}

	// The researcher's model sees search and fetch, not the record functions,
	// and the small model inside search sees no tool.
	if names := model.request(t, 0).tools(t); !slices.Equal(names, []string{"fetch", "search"}) && !slices.Equal(names, []string{"search", "fetch"}) {
		t.Errorf("the researcher saw the tools %v", names)
	}
	small := model.request(t, 1)
	if string(small.Body["model"]) != `"claude-haiku-5-5"` || small.tools(t) != nil {
		t.Errorf("the search model's call: model %s, tools %v", small.Body["model"], small.tools(t))
	}
	if web.key != "a-search-key" {
		t.Errorf("the search service got the key %q", web.key)
	}
	// The researcher got the summary with its link, and the page to its end.
	if got := string(model.request(t, 2).Body["messages"]); !strings.Contains(got, "It starts fast [1].") || !strings.Contains(got, web.URL+"/page") {
		t.Errorf("the search result that the researcher got: %s", got)
	}
	if got := string(model.request(t, 3).Body["messages"]); !strings.Contains(got, "names a zebra") || strings.Contains(got, "truncated") {
		t.Errorf("the researcher did not get the whole page: %s", got)
	}
	if retry := string(model.request(t, 4).Body["messages"]); !strings.Contains(retry, "finding 2: the quote is not on the page") {
		t.Errorf("the wrong quote did not go back to the model: %s", retry)
	}

	// The finding with a quote from the page is kept. The other is dropped, on record.
	var output struct {
		Findings, Dropped []struct {
			Angle             int
			Claim, URL, Quote string
			Source, Reason    string
		}
		Gaps []struct {
			Angle int
			Text  string
		}
	}
	if err := json.Unmarshal(env.Output, &output); err != nil {
		t.Fatal(err)
	}
	if len(output.Findings) != 1 || output.Findings[0].Angle != 1 || output.Findings[0].Claim != "The sandbox starts in 150 ms." {
		t.Errorf("the findings are %s", env.Output)
	}
	// The finding names the stored page that holds its quote.
	if want := fmt.Sprintf("%x", sha256.Sum256([]byte(localPage))); len(output.Findings) == 1 && output.Findings[0].Source != want {
		t.Errorf("the finding's source is %q, want the page's digest %s", output.Findings[0].Source, want)
	}
	if len(output.Dropped) != 1 || !strings.Contains(output.Dropped[0].Reason, "not on the page") || len(output.Gaps) != 1 {
		t.Errorf("the dropped finding and the gap are %s", env.Output)
	}

	// Each source was requested once, and the step got it as it came: the
	// records come from the session's cache.
	if web.count("/search") != 1 || web.count("/page") != 1 {
		t.Errorf("requests: %d searches, %d pages, want one each", web.count("/search"), web.count("/page"))
	}
	if len(env.Artifacts) != 2 {
		t.Fatalf("the envelope has %d artifacts, want the page and the search answer", len(env.Artifacts))
	}
	var page bool
	for _, a := range env.Artifacts {
		page = page || (a.MediaType == "text/html" && a.Content == localPage && strings.HasPrefix(a.Name, "sources/"))
	}
	if !page {
		t.Errorf("no artifact holds the page as it came")
	}
	if env.ToolCalls["search"] != 1 || env.ToolCalls["fetch"] != 1 || len(env.Conversations) != 2 {
		t.Errorf("tool calls %v, %d conversations", env.ToolCalls, len(env.Conversations))
	}
	if c := string(env.Conversations[0]); !strings.Contains(c, `"kind": "tool_call"`) || !strings.Contains(c, `"kind": "tool_result"`) {
		t.Errorf("the researcher's conversation holds no tool call and result")
	}
}

func TestAResearcherIsToldWhenItsBudgetIsNearlyUsedUp(t *testing.T) {
	web := newLocalWeb(t)
	// A model that never stops fetching.
	model, env := researchOneAngle(t, web, standInReply{Tool: "fetch", Input: fmt.Sprintf(`{"url": %q}`, web.URL+"/page")})

	if env.Outcome != Limit || len(env.Conversations) != 1 {
		t.Fatalf("research ended as %s with %d conversations: %s", env.Outcome, len(env.Conversations), env.Error)
	}
	if model.count() != 24 {
		t.Fatalf("the model was called %d times, want the budget of 24", model.count())
	}
	told := func(i int) bool {
		return strings.Contains(string(model.request(t, i).Body["messages"]), "Your budget is nearly used up")
	}
	if told(19) || !told(20) {
		t.Errorf("the model was told at the wrong call: call 20 %v, call 21 %v", told(19), told(20))
	}
	if web.count("/page") != 1 {
		t.Errorf("the page was requested %d times", web.count("/page"))
	}
}

func TestASummaryThatIsCutOffIsOnRecord(t *testing.T) {
	web := newLocalWeb(t)
	findings := fmt.Sprintf(`{"findings": [{"claim": "The sandbox starts in 150 ms.", "url": %q,
		"quote": "starts in 150 milliseconds on the test machine"}], "gaps": []}`, web.URL+"/page")
	model, env := researchOneAngle(t, web,
		standInReply{Tool: "search", Input: `{"query": "sandbox start time"}`},
		standInReply{Text: "It starts", Stop: "max_tokens"}, // the small model, cut off at its cap
		standInReply{Tool: "fetch", Input: fmt.Sprintf(`{"url": %q}`, web.URL+"/page")},
		standInReply{Text: findings},
	)
	if env.Outcome != Done {
		t.Fatalf("research ended as %s: %s", env.Outcome, env.Error)
	}
	// The researcher still gets the links, and the failed call is on record.
	if got := string(model.request(t, 2).Body["messages"]); !strings.Contains(got, "No summary: the small model's call failed.") || !strings.Contains(got, web.URL+"/page") {
		t.Errorf("the search result that the researcher got: %s", got)
	}
	if len(env.Conversations) != 2 || !strings.Contains(string(env.Conversations[1]), "model finished: max_tokens") {
		t.Errorf("the small model's failed call is not on record: %s", env.Conversations)
	}
}

func TestACutOffReplyIsAskedForOnceMoreWithTwiceTheRoom(t *testing.T) {
	web := newLocalWeb(t)
	findings := fmt.Sprintf(`{"findings": [{"claim": "The sandbox starts in 150 ms.", "url": %q,
		"quote": "starts in 150 milliseconds on the test machine"}], "gaps": []}`, web.URL+"/page")
	model, env := researchOneAngle(t, web,
		standInReply{Tool: "fetch", Input: fmt.Sprintf(`{"url": %q}`, web.URL+"/page")},
		standInReply{Text: `{"findings": [`, Stop: "max_tokens"},
		standInReply{Text: findings},
	)
	// The work before the cut-off reply is not lost.
	if env.Outcome != Done || env.ToolCalls["fetch"] != 1 {
		t.Fatalf("research ended as %s with tool calls %v: %s", env.Outcome, env.ToolCalls, env.Error)
	}
	first, second := model.request(t, 1).Body, model.request(t, 2).Body
	if string(first["max_tokens"]) != "32000" || string(second["max_tokens"]) != "64000" {
		t.Errorf("max_tokens was %s and then %s, want 32000 and 64000", first["max_tokens"], second["max_tokens"])
	}
	if string(first["messages"]) != string(second["messages"]) {
		t.Errorf("the second call did not send the same messages")
	}
}

func TestAReplyThatIsCutOffTwiceEndsTheAngleAsLimit(t *testing.T) {
	web := newLocalWeb(t)
	model, env := researchOneAngle(t, web, standInReply{Text: `{"findings": [`, Stop: "max_tokens"})
	if env.Outcome != Limit || !strings.Contains(env.Error, "a reply was cut off (model finished: max_tokens)") {
		t.Fatalf("research ended as %s: %s", env.Outcome, env.Error)
	}
	if model.count() != 2 {
		t.Errorf("the model was called %d times, want 2", model.count())
	}
}

// writeBundle is what the kernel gives the write step: the plan and the
// findings of one angle.
const writeBundle = `{"input": {"question": "A or B?"}, "outputs": {
	"scope": {"angles": [{"question": "How fast does A start?", "why": "Speed decides."}]},
	"research": {"findings": [{"angle": 1, "claim": "A starts in 150 ms.", "url": "https://a.example/guide",
		"quote": "starts in 150 milliseconds", "source": "0a"}],
		"gaps": [{"angle": 1, "text": "No figure for B."}], "dropped": []}}}`

func TestWriteReturnsTheReportItsModelWrote(t *testing.T) {
	report := "# A or B\n\n" + strings.Repeat("A starts fast. ", 80) + "[The guide](https://a.example/guide) says so."
	model, env := launchResearch(t, "write", writeBundle, standInReply{Text: report}, standInReply{Text: "OK"})
	if env.Outcome != Done {
		t.Fatalf("write ended as %s: %s", env.Outcome, env.Error)
	}
	// The step counted the words and told the writer, who had nothing to cut.
	if told := string(model.request(t, 1).Body["messages"]); model.count() != 2 || !strings.Contains(told, "A program counted your report: 247 words in all, and 244 words in the part before the second heading") {
		t.Errorf("the writer was not told its report's length: %d calls, %s", model.count(), told)
	}

	// The report is the artifact, and the output counts what a reader of
	// the journal wants to know.
	if len(env.Artifacts) != 1 || env.Artifacts[0].Name != "report.md" || env.Artifacts[0].Content != report+"\n" {
		t.Errorf("the artifacts are %+v", env.Artifacts)
	}
	if want := `{"title": "A or B", "words": 247, "sources": 1, "shortened": false}`; string(env.Output) != want {
		t.Errorf("write's output is %s, want %s", env.Output, want)
	}

	// The writer has no tool, and its prompt holds the request and what the
	// researcher found.
	got := model.request(t, 0)
	if string(got.Body["model"]) != `"claude-opus-5-5"` || string(got.Body["max_tokens"]) != "32000" || got.tools(t) != nil {
		t.Errorf("the request: model %s, max_tokens %s, tools %v", got.Body["model"], got.Body["max_tokens"], got.tools(t))
	}
	var prompts []struct{ Content []struct{ Text string } }
	if err := json.Unmarshal(got.Body["messages"], &prompts); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"<request>\nA or B?\n</request>", "How fast does A start?", "A starts in 150 ms.",
		"https://a.example/guide", "starts in 150 milliseconds", "No figure for B."} {
		if len(prompts) != 1 || !strings.Contains(prompts[0].Content[0].Text, want) {
			t.Errorf("the prompt does not hold %q: %s", want, got.Body["messages"])
		}
	}
	if len(env.Conversations) != 1 {
		t.Errorf("the envelope has %d conversations", len(env.Conversations))
	}
}

func TestWriteSendsBackAnAddressThatIsNoFinding(t *testing.T) {
	report := "# A or B\n\n" + strings.Repeat("A starts fast. ", 80) + "[A blog](https://b.example/post) says so."
	model, env := launchResearch(t, "write", writeBundle, standInReply{Text: report})

	if env.Outcome != Invalid || !strings.Contains(env.Error, "https://b.example/post is not the address of a finding") {
		t.Fatalf("write ended as %s: %s", env.Outcome, env.Error)
	}
	if model.count() != 2 {
		t.Fatalf("the model was called %d times, want 2", model.count())
	}
	if second := string(model.request(t, 1).Body["messages"]); !strings.Contains(second, "https://b.example/post is not the address of a finding") {
		t.Errorf("the second call does not hold the error: %s", second)
	}
	if len(env.Artifacts) != 0 {
		t.Errorf("a report that failed its check is an artifact")
	}
}

func TestWriteTakesAShorterReportThatPassesTheCheck(t *testing.T) {
	long := "# A or B\n\n" + strings.Repeat("A starts fast. ", 200) + "[The guide](https://a.example/guide) says so."
	short := "# A or B\n\n" + strings.Repeat("A starts fast. ", 80) + "[The guide](https://a.example/guide) says so."
	_, env := launchResearch(t, "write", writeBundle, standInReply{Text: long}, standInReply{Text: short})
	if env.Outcome != Done || len(env.Artifacts) != 1 || env.Artifacts[0].Content != short+"\n" || !strings.Contains(string(env.Output), `"shortened": true`) {
		t.Fatalf("write ended as %s with output %s: %s", env.Outcome, env.Output, env.Error)
	}

	// A shorter report that fails the check is not taken.
	broken := "# A or B\n\n" + strings.Repeat("A starts fast. ", 80) + "[A blog](https://b.example/post) says so."
	_, env = launchResearch(t, "write", writeBundle, standInReply{Text: long}, standInReply{Text: broken})
	if env.Outcome != Done || len(env.Artifacts) != 1 || env.Artifacts[0].Content != long+"\n" || !strings.Contains(string(env.Output), `"shortened": false`) {
		t.Fatalf("write ended as %s with output %s: %s", env.Outcome, env.Output, env.Error)
	}
}

func TestWriteSendsBackAFigureThatNoFindingOfItsPageHolds(t *testing.T) {
	body := "# A or B\n\n" + strings.Repeat("A starts fast. ", 80)
	wrong := body + "A starts in 90 ms ([The guide](https://a.example/guide))."
	right := body + "A starts in 150 ms ([The guide](https://a.example/guide))."
	model, env := launchResearch(t, "write", writeBundle, standInReply{Text: wrong}, standInReply{Text: right}, standInReply{Text: "OK"})
	if env.Outcome != Done || len(env.Artifacts) != 1 || env.Artifacts[0].Content != right+"\n" {
		t.Fatalf("write ended as %s with output %s: %s", env.Outcome, env.Output, env.Error)
	}
	// The second call names the sentence, its figure and the findings of its page.
	second := string(model.request(t, 1).Body["messages"])
	for _, want := range []string{"A starts in 90 ms ([The guide](https://a.example/guide)).", "90", "A starts in 150 ms.", "starts in 150 milliseconds"} {
		if model.count() != 3 || !strings.Contains(second, want) {
			t.Errorf("the second call does not hold %q: %d calls, %s", want, model.count(), second)
		}
	}
	if strings.Contains(string(env.Output), "unmatched_figures") {
		t.Errorf("a report whose figures passed lists unmatched figures: %s", env.Output)
	}
}

func TestWriteKeepsAReportWhoseFiguresFailTwiceAndListsThem(t *testing.T) {
	wrong := "# A or B\n\n" + strings.Repeat("A starts fast. ", 80) + "A starts in 90 ms ([The guide](https://a.example/guide))."
	model, env := launchResearch(t, "write", writeBundle, standInReply{Text: wrong}, standInReply{Text: wrong}, standInReply{Text: "OK"})
	if env.Outcome != Done || len(env.Artifacts) != 1 || env.Artifacts[0].Content != wrong+"\n" {
		t.Fatalf("write ended as %s with output %s: %s", env.Outcome, env.Output, env.Error)
	}
	if model.count() != 3 {
		t.Errorf("the model was called %d times, want 3", model.count())
	}
	want := `"unmatched_figures": [{"sentence": "A starts in 90 ms ([The guide](https://a.example/guide)).", "urls": ["https://a.example/guide"], "figures": ["90"]}]`
	if !strings.Contains(string(env.Output), want) {
		t.Errorf("write's output is %s, want it to hold %s", env.Output, want)
	}
}
