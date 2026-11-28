//go:build integration

package main

import (
	"context"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"
)

// pageAddress finds the address that loom open prints for a page.
var pageAddress = regexp.MustCompile(`page: http://(127\.0\.0\.1:\d+)`)

// Scenario: A page function of a module returns its result.
// Done when: the integration test gets the stand-in page's result through
// Dagger.
//
// The toy workflow module lies outside the modules folder and answers from
// files, through the stand-in for dagger. Its gate names the stand-in page
// function of the real stub module, which the stand-in hands to the real
// dagger on a local engine, with the kernel's own arguments. The test asks
// the stand-in page to send a canned result with POST /send (assumption of
// this test, for A24). The page adds its token and posts the result to the
// kernel's listener. No step calls a model.
func TestOpenAPageFunctionOfAModuleReturnsItsResult(t *testing.T) {
	bin, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	script, err := filepath.Abs("../../internal/kernel/testdata/fake-dagger.sh")
	if err != nil {
		t.Fatal(err)
	}
	modules, err := filepath.Abs("../../modules")
	if err != nil {
		t.Fatal(err)
	}
	toy := filepath.Join(t.TempDir(), "toy")
	if err := os.Mkdir(toy, 0o755); err != nil {
		t.Fatal(err)
	}
	write := `{"outcome": "done", "output": {"title": "T"}, "artifacts": [
		{"name": "report.md", "why": "The stand-in returns it.", "media_type": "text/markdown", "content": ` + jsonString(reportText) + `}]}`
	files := map[string]string{
		"workflow.json": pageTopology(commandMethod + ", " + pageMethodFor("stub", "report.md")),
		"write.json":    write,
		"publish.json":  `{"outcome": "done", "output": {"title": "T"}}`,
	}
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(toy, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("LOOM_HOME", t.TempDir())
	t.Setenv("LOOM_MODULES", modules)
	t.Setenv("LOOM_DAGGER", bin)
	t.Setenv(fakeScriptEnv, script)
	t.Setenv("LOOM_PROXY_ADDR", "127.0.0.1:0")
	t.Setenv("ANTHROPIC_API_KEY", "a-key-for-the-stand-in")

	id := strings.TrimSpace(loom(t, "start", toy, "why is the sky blue?"))
	loom(t, "serve", "--drain")
	w := gateWorld{run: id}
	w.stillWaits(t)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	var out syncBuffer
	done := make(chan error, 1)
	go func() { done <- run(ctx, []string{"open", id}, &out) }()

	var addr string
	for addr == "" {
		if m := pageAddress.FindStringSubmatch(out.String()); m != nil {
			addr = m[1]
			break
		}
		select {
		case err := <-done:
			t.Fatalf("loom open ended before it printed the page's address: %v\nprinted:\n%s", firstLine(errText(err)), out.String())
		case <-ctx.Done():
			t.Fatalf("loom open printed no page address in five minutes:\n%s", out.String())
		case <-time.After(100 * time.Millisecond):
		}
	}

	canned := `{"result": "approve", "comment": "a canned remark", "records": [` +
		pageComment("report.md", "gamma three", "a canned comment") + `]}`
	if resp, err := http.Post("http://"+addr+"/send", "application/json", strings.NewReader(canned)); err == nil {
		// The kernel may stop the page before it answers.
		resp.Body.Close()
	}

	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("loom open: %v\nprinted:\n%s", err, out.String())
		}
	case <-ctx.Done():
		t.Fatalf("loom open did not end after the stand-in page sent its result:\n%s", out.String())
	}

	if got := loom(t, "status", id); strings.Contains(got, "waiting") {
		t.Errorf("the run still waits after the page's result:\n%s", got)
	}
	list := loom(t, "feedback", "list", id)
	answer := answerLines(list)
	if len(answer) != 1 {
		t.Fatalf("the list has %d records of kind answer, want 1:\n%s", len(answer), list)
	}
	mustContain(t, "the answer record", answer[0], "approve", "a canned remark")
	comments := commentLines(list)
	if len(comments) != 1 {
		t.Fatalf("the list has %d comments, want 1:\n%s", len(comments), list)
	}
	mustContain(t, "the comment", comments[0], "report.md", "gamma three", "a canned comment")
	if answers(addr) {
		t.Errorf("the page's address %s still answers after loom open ended", addr)
	}
}

func errText(err error) string {
	if err == nil {
		return "no error"
	}
	return err.Error()
}
