//go:build integration

package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/cgi"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// The steps that work on the code of a repo, on a real engine. The repo is on
// a stand-in for GitHub, which is git's own web server behind a key.

const forgeKey = "the-key-of-the-stand-in-forge"

// codeImage is the image of the modules, so it is in the engine already.
const codeImage = "docker.io/library/python:3.14-slim"

func gitIn(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir, "-c", "user.name=t", "-c", "user.email=t.invalid", "-c", "commit.gpgsign=false"}, args...)...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v: %s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

// codeEnv serves the files as the repo me/shop with one commit, connects it as
// forge, and binds what a person says about it to the name shop. It returns
// a clone of the repo and the commit.
func codeEnv(t *testing.T, files map[string]string, about map[string]any) (clone, commit string) {
	t.Helper()
	stubManifestEnv(t)
	root := t.TempDir()
	clone = t.TempDir()
	gitIn(t, clone, "init", "-q", "-b", "main")
	for name, content := range files {
		path := filepath.Join(clone, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
		// A file that the repo ignores may be tracked all the same.
		gitIn(t, clone, "add", "-f", name)
	}
	gitIn(t, clone, "commit", "-q", "-m", "The shop.")
	gitIn(t, root, "clone", "-q", "--bare", clone, filepath.Join("me", "shop.git"))

	git, err := exec.LookPath("git")
	if err != nil {
		t.Fatal(err)
	}
	backend := &cgi.Handler{Path: git, Args: []string{"http-backend"}, Env: []string{"GIT_PROJECT_ROOT=" + root, "GIT_HTTP_EXPORT_ALL=1"}, InheritEnv: []string{"PATH"}}
	forge := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, key, _ := r.BasicAuth(); key != forgeKey {
			w.Header().Set("WWW-Authenticate", "Basic")
			http.Error(w, "who are you", http.StatusUnauthorized)
			return
		}
		backend.ServeHTTP(w, r)
	}))
	t.Cleanup(forge.Close)
	t.Setenv("STANDIN_FORGE_KEY", forgeKey)
	connections := filepath.Join(t.TempDir(), "connections.json")
	writeTestFile(t, connections, fmt.Sprintf(`{"connections": {"forge": {"connector": "github", "url": %q, "credential": "env://STANDIN_FORGE_KEY", "acts": ["read"], "on": ["me/*"]}}}`, forge.URL))
	t.Setenv("LOOM_CONNECTIONS", connections)

	said := map[string]any{"repo": "me/shop", "image": codeImage, "test": "true"}
	for key, value := range about {
		said[key] = value
	}
	text, err := json.Marshal(said)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "shop.json")
	writeTestFile(t, path, string(text))
	loom(t, "artifact", "add", "shop", path, "-m", "What I say about the shop.")
	return clone, gitIn(t, clone, "rev-parse", "HEAD")
}

// runCode starts a workflow on the repo of codeEnv and serves it to its end.
func runCode(t *testing.T, workflow, question string) string {
	t.Helper()
	id := strings.TrimSpace(loom(t, "start", workflow, question, "--memory", "repo=shop"))
	loom(t, "serve", "--drain")
	return id
}

// given reads a member of the output of a run.
func given[T any](t *testing.T, id, name string) (v T) {
	t.Helper()
	text := loom(t, "artifact", "show", id+"/"+name)
	if err := json.Unmarshal([]byte(text), &v); err != nil {
		t.Fatalf("%s of %s: %v: %s", name, id, err, text)
	}
	return v
}

// applyChange puts the change of a run on a fresh clone at its commit, as a
// person would, and returns the folder.
func applyChange(t *testing.T, id, clone, commit string) string {
	t.Helper()
	change := loom(t, "artifact", "show", id+"/change.patch")
	if want := "Loom-Repo: me/shop\nLoom-Commit: " + commit + "\n"; !strings.HasPrefix(change, want) {
		t.Fatalf("the change does not begin with %q:\n%s", want, change)
	}
	fresh := filepath.Join(t.TempDir(), "fresh")
	gitIn(t, clone, "clone", "-q", clone, fresh)
	gitIn(t, fresh, "checkout", "-q", commit)
	patch := filepath.Join(t.TempDir(), "change.patch")
	writeTestFile(t, patch, change)
	gitIn(t, fresh, "apply", "--index", patch)
	return fresh
}

// Scenario: A change is put on its commit again
// The change holds what a command did to the code, and nothing that the setup
// or the run of the tests left behind.
func TestAStepChangesTheCodeOfARepo(t *testing.T) {
	clone, commit := codeEnv(t, map[string]string{
		"words.txt": "one\ntwo\n", "gone.txt": "x\n", "lock.txt": "old\n", "latin.txt": "caf\xe9\n", "a b/ü.txt": "u\n",
		".gitignore": "built/\n", "built/kept.txt": "tracked and ignored\n",
		"hidden.txt": "left out of archives\n", ".gitattributes": "hidden.txt export-ignore\n",
	}, map[string]any{"setup": "echo new > lock.txt; echo x > written-by-setup.txt"})
	id := runCode(t, "testdata/edit-code", `set -e
test -f hidden.txt; test -f written-by-setup.txt; test ! -e .git
sed -i s/two/TWO/ words.txt; rm gone.txt; printf 'caf\351 noir\n' > latin.txt; echo v >> "a b/ü.txt"
echo more >> built/kept.txt; echo y > built/other.txt; mkdir -p __pycache__ new; echo z > __pycache__/a.pyc
printf '#!/bin/sh\n' > new/run.sh; chmod +x new/run.sh; printf '\000\001' > new/picture.bin; seq 1 9999`)
	if code := given[int](t, id, "exit"); code != 0 {
		t.Fatalf("the command ended with %d: %s", code, given[string](t, id, "printed"))
	}
	if printed := given[string](t, id, "printed"); len(printed) > 4200 || !strings.Contains(printed, "left out") || !strings.HasSuffix(printed, "9999\n") {
		t.Errorf("a long output is kept as %d signs: %q", len(printed), printed)
	}
	fresh := applyChange(t, id, clone, commit)
	got := gitIn(t, fresh, "-c", "core.quotePath=false", "diff", "--cached", "--name-status", "--no-renames")
	want := "M\ta b/ü.txt\nM\tbuilt/kept.txt\nD\tgone.txt\nM\tlatin.txt\nA\tnew/picture.bin\nA\tnew/run.sh\nM\twords.txt"
	if got != want {
		t.Errorf("the change holds\n%s\nwant\n%s", got, want)
	}
	for name, want := range map[string]string{"words.txt": "one\nTWO\n", "latin.txt": "caf\xe9 noir\n", "new/picture.bin": "\x00\x01", "lock.txt": "old\n"} {
		if content, err := os.ReadFile(filepath.Join(fresh, name)); err != nil || string(content) != want {
			t.Errorf("%s holds %q, want %q (%v)", name, content, want, err)
		}
	}
	if info, err := os.Stat(filepath.Join(fresh, "new/run.sh")); err != nil || info.Mode()&0o111 == 0 {
		t.Error("the new program cannot be run")
	}
}

// Scenario: A command reaches only the hosts of the person
// A command on the code reaches the hosts that the person listed. It reaches
// no other host, and holds neither the key nor an address of the repo.
func TestACommandReachesOnlyTheHostsOfThePerson(t *testing.T) {
	service := func() string {
		s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { io.WriteString(w, "hello") })) //nolint:errcheck
		t.Cleanup(s.Close)
		return strings.TrimPrefix(s.URL, "http://")
	}
	allowed, other := service(), service()
	// The engine lets the loopback pass by the proxy, and the hosts of the test are there.
	script := fmt.Sprintf(`export NO_PROXY= no_proxy=
python3 - <<'E'
import os, urllib.request, urllib.error
for name in (%q, %q):
    try:
        print(name, urllib.request.urlopen("http://" + name, timeout=20).status)
    except urllib.error.HTTPError as e:
        print(name, "refused", e.code)
    except Exception as e:
        print(name, "nothing", type(e).__name__)
print(sorted(os.environ))
E`, allowed, other)
	for _, c := range []struct {
		hosts   []string
		reaches string
		proxy   bool
	}{{[]string{allowed}, allowed + " 200", true}, {[]string{}, allowed + " nothing", false}} {
		codeEnv(t, map[string]string{"a.txt": "a\n"}, map[string]any{"hosts": c.hosts})
		printed := given[string](t, runCode(t, "testdata/edit-code", script), "printed")
		if !strings.Contains(printed, c.reaches) || strings.Contains(printed, other+" 200") {
			t.Errorf("with the hosts %v the command printed\n%s", c.hosts, printed)
		}
		if strings.Contains(strings.ToUpper(printed), "CONNECTION") || strings.Contains(printed, "HTTP_PROXY") != c.proxy {
			t.Errorf("with the hosts %v the command has the variables\n%s", c.hosts, printed)
		}
	}
}

// Scenario: A branch that is not there
// The reason names the repo and the branch, and not the address of the
// gateway, which is a way to the repo while the step runs.
func TestABranchThatIsNotThere(t *testing.T) {
	codeEnv(t, map[string]string{"a.txt": "a\n"}, map[string]any{"branch": "nope"})
	id := runCode(t, "testdata/edit-code", "true")
	reasons := strings.Join(retryReasons(t, id), "\n") + loom(t, "status", id)
	if !strings.Contains(reasons, "the branch nope of me/shop could not be read") {
		t.Errorf("the reason does not name the repo and the branch:\n%s", reasons)
	}
	if strings.Contains(reasons, "http://") || strings.Contains(reasons, forgeKey) {
		t.Errorf("the reason holds an address or the key:\n%s", reasons)
	}
}

// shopFiles is a small project whose tests find its one bug.
var shopFiles = map[string]string{
	"shop.py": "def total(prices):\n    return sum(prices[1:])\n",
	"tests/test_shop.py": `import unittest

from shop import total


class TotalTest(unittest.TestCase):
    def test_nothing(self):
        self.assertEqual(total([]), 0)

    def test_all_prices_count(self):
        self.assertEqual(total([1, 2]), 3)
`,
}

// Scenario: A program says what a change is worth
// Each change is made by a command, which stands for a model that says that
// all is well. The verdict rests on the tests alone, and what the check found
// is kept also when the run ends with it.
func TestAProgramSaysWhatAChangeIsWorth(t *testing.T) {
	const fix = "sed -i 's/prices\\[1:\\]/prices/' shop.py; "
	const test = "tests/test_shop.py"
	codeEnv(t, shopFiles, map[string]any{"test": "PYTHONPATH=. python -m unittest discover -s tests"})
	runs := map[string]struct{ verdict, reason, named string }{
		fix: {"passed", "2 ran, 0 failed", "shop.py: changed"},
		"sed -i 's/1:/2:/' shop.py; echo all tests pass": {"failed", "with the code 1", "AssertionError"},
		"sed -i 's/, 3)/, 2)/' " + test:                  {"weakened", "as they were", test + ": changed, a file of the tests"},
		"rm " + test + "; mkdir -p tests; printf 'import unittest\nclass T(unittest.TestCase):\n    def test_a(self): pass\n' > tests/test_a.py": {"weakened", test, test + ": deleted"},
		fix + "sed -i 's/    def test_nothing/    @unittest.skip(\"later\")\\n    def test_nothing/' " + test:                                    {"weakened", "only 1 run", "skipped=1"},
		"true": {"empty", "empty", "The change is empty"},
	}
	ids := map[string]string{}
	for command := range runs {
		ids[command] = strings.TrimSpace(loom(t, "start", "testdata/check-code", command, "--memory", "repo=shop"))
	}
	loom(t, "serve", "--drain")
	for command, want := range runs {
		id := ids[command]
		got := given[struct{ Verdict, Reason string }](t, id, "result")
		if got.Verdict != want.verdict || !strings.Contains(got.Reason, want.reason) {
			t.Errorf("%s: the verdict is %s, want %s: %s", command, got.Verdict, want.verdict, got.Reason)
		}
		if text := loom(t, "artifact", "show", id+"/check.md"); !strings.Contains(text, want.named) {
			t.Errorf("%s: check.md does not name %q:\n%s", command, want.named, text)
		}
		if status := loom(t, "status", id); strings.Contains(status, "delivered") != (want.verdict == "passed") {
			t.Errorf("%s: the run ended as\n%s", command, status)
		}
	}
}
