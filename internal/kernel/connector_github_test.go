package kernel

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"testing"
)

// pkt writes one line of git's protocol.
func pkt(line string) string { return fmt.Sprintf("%04x%s", len(line)+4, line) }

func TestTheConnectorOfGitHubNamesTheAct(t *testing.T) {
	zero, a, b := strings.Repeat("0", 40), strings.Repeat("a", 40), strings.Repeat("b", 40)
	const caps = "\x00 report-status side-band-64k object-format=sha1 agent=git/2.50"
	const push = "me/shop.git/git-receive-pack"
	for _, c := range []struct {
		method, address, body string
		want                  string // the acts, or "" for a refusal
	}{
		{"GET", "me/shop.git/info/refs?service=git-upload-pack", "", "read on me/shop"},
		{"GET", "me/shop/info/refs?service=git-receive-pack", "", "read on me/shop"},
		{"GET", "me/shop.git/info/refs", "", ""},
		{"GET", "me/shop.git/HEAD", "", ""},
		{"POST", "me/shop.git/git-upload-pack", "0000", "read on me/shop"},
		{"POST", push, "0000", "read on me/shop"},
		{"POST", push, pkt(a+" "+b+" refs/heads/loom/r-1"+caps) + "0000PACK", "push on me/shop#loom/r-1"},
		{"POST", push, pkt("shallow "+a) + pkt(a+" "+b+" refs/heads/x"+caps) + "0000PACK", "push on me/shop#x"},
		{"POST", push, pkt(zero+" "+b+" refs/heads/x"+caps) + pkt(a+" "+b+" refs/heads/main") + pkt(a+" "+zero+" refs/heads/old") + pkt(zero+" "+b+" refs/tags/v1") + "0000PACK",
			"push on me/shop#x, push on me/shop#main, delete-branch on me/shop#old, push-tag on me/shop#tag/v1"},
		{"POST", push, pkt(zero+" "+b+" refs/pull/1/head"+caps) + "0000", ""},
		{"POST", push, pkt(zero+" "+b+" refs/heads/a#b"+caps) + "0000", ""},
		{"POST", push, pkt(zero + " " + b + " refs/heads/a\x00 report-status push-options"), ""},
		{"POST", push, pkt("push-cert\x00 report-status") + "0000", ""},
		{"POST", push, pkt(zero + " " + b + " refs/heads/a" + caps), ""}, // no end of the commands
		{"POST", push, pkt(zero+" "+b+" refs/heads/a"+caps) + pkt(zero+" "+b+" refs/heads/c\x00 push-options") + "0000", ""},
		{"POST", push, "PACK", ""},
		{"POST", push, "", ""},
		{"POST", "me/shop.git/info/lfs/objects/batch", "{}", ""},
		{"GET", "api/v3/repos/me/shop", "", "read on me/shop"},
		{"GET", "api/v3/repos/me/shop/pulls/7/merge?a=1", "", "read on me/shop"},
		{"POST", "api/v3/repos/me/shop/pulls", "{}", "open-pull-request on me/shop"},
		{"PATCH", "api/v3/repos/me/shop/pulls/7", "{}", "edit-pull-request on me/shop#pull/7"},
		{"PUT", "api/v3/repos/me/shop/pulls/7/merge", "{}", "merge on me/shop#pull/7"},
		{"POST", "api/v3/repos/me/shop/issues/7/comments", "{}", "comment on me/shop#issue/7"},
		{"POST", "api/v3/repos/me/shop/merges", "{}", ""},
		{"PUT", "api/v3/repos/me/shop/contents/a.txt", "{}", ""},
		{"PATCH", "api/v3/repos/me/shop/git/refs/heads/main", "{}", ""},
		{"DELETE", "api/v3/repos/me/shop", "", ""},
		{"POST", "api/v3/repos/me/shop/pulls?_method=delete", "{}", ""},
		{"POST", "api/graphql", "{}", ""},
		{"POST", "api/v3/graphql", "{}", ""},
		{"GET", "api/v3/user", "", ""},
		{"GET", "me", "", ""},
	} {
		u, err := url.Parse("/" + c.address)
		if err != nil {
			t.Fatal(err)
		}
		r, err := http.NewRequest(c.method, u.String(), nil)
		if err != nil {
			t.Fatal(err)
		}
		p := passing{path: strings.TrimPrefix(u.EscapedPath(), "/")}
		seen, err := p.look(r, []byte(c.body), true)
		if err != nil {
			t.Fatal(err)
		}
		acts, err := githubConnector{}.judge(seen)
		var got []string
		for _, act := range acts {
			got = append(got, act.String())
			if cerr := (githubConnector{}).checkAct(act.Name); cerr != nil {
				t.Error(cerr)
			}
		}
		if strings.Join(got, ", ") != c.want || (err == nil) != (c.want != "") {
			t.Errorf("%s %s: got %v, %v, want %q", c.method, c.address, got, err, c.want)
		}
	}
}

// Both addresses of GitHub are behind one connection, each with the form of
// login that it takes. A push of two branches needs leave for both.
func TestAConnectionToGitHubServesGitAndTheAPI(t *testing.T) {
	t.Setenv("STANDIN_KEY", standInKey)
	git := newOutsideService(t, func(w http.ResponseWriter, _ *http.Request) { io.WriteString(w, "git") })        //nolint:errcheck
	api := newOutsideService(t, func(w http.ResponseWriter, _ *http.Request) { w.Header().Set("Location", "x") }) //nolint:errcheck
	store := callStore(t)
	file := `{"connections": {"forge": {"connector": "github", "url": "` + git.URL + `", "api_url": "` + api.URL + `", "credential": "env://STANDIN_KEY",
		"acts": ["read", "push", "open-pull-request", "merge"], "on": ["me/shop"]}}}`
	_, l := openGateway(t, store, file, Grant{Connection: "forge", Acts: []string{"read", "push", "open-pull-request"}, On: []string{"me/shop#loom/{run}", "*"}},
		Grant{Connection: "forge", Acts: []string{"read"}, On: []string{"me/shop"}})
	_, narrow := openGateway(t, store, file, Grant{Connection: "forge", Acts: []string{"push"}, On: []string{"me/shop#loom/{run}"}})
	base := l.ConnectionURL("forge")

	if status, body, _ := callOut(t, "GET", base+"/me/shop.git/info/refs?service=git-upload-pack", "", nil); status != 200 || body != "git" {
		t.Fatalf("git: got %d %q", status, body)
	}
	if got := git.got[0]; got.Header.Get("Authorization") != basicAuth("x-access-token", standInKey) {
		t.Fatalf("git got %v", got.Header)
	}
	if status, _, _ := callOut(t, "POST", base+"/api/v3/repos/me/shop/pulls", "{}", nil); status != 200 {
		t.Fatalf("the API: got %d", status)
	}
	if got := api.got[0]; got.URL.Path != "/repos/me/shop/pulls" || got.Header.Get("Authorization") != "Bearer "+standInKey {
		t.Fatalf("the API got %s %v", got.URL, got.Header)
	}
	for _, path := range []string{"/api/v3/repos/me/shop/pulls/7/merge", "/api/v3/repos/you/shop/pulls"} {
		method := "PUT"
		if strings.HasSuffix(path, "pulls") {
			method = "POST"
		}
		if status, _, _ := callOut(t, method, base+path, "{}", nil); status != 403 {
			t.Errorf("%s: got %d", path, status)
		}
	}
	a, b := strings.Repeat("a", 40), strings.Repeat("b", 40)
	own := pkt(a + " " + b + " refs/heads/loom/" + callRun + "\x00 report-status")
	address := narrow.ConnectionURL("forge") + "/me/shop.git/git-receive-pack"
	if status, _, _ := callOut(t, "POST", address, own+"0000PACK", nil); status != 200 {
		t.Errorf("a push to the branch of the run: got %d", status)
	}
	before := git.calls()
	if status, body, _ := callOut(t, "POST", address, own+pkt(a+" "+b+" refs/heads/main")+"0000PACK", nil); status != 403 || !strings.Contains(body, "push on me/shop#main") {
		t.Errorf("a push to main beside it: got %d %q", status, body)
	}
	if git.calls() != before || api.calls() != 1 {
		t.Error("a refused call went out")
	}
	last := outsideCalls(t, store, callRun)
	if c := last[len(last)-1]; !slices.Equal(c.Acts, []Act{{"push", "me/shop#loom/" + callRun}, {"push", "me/shop#main"}}) || c.Outcome != OutsideRefused {
		t.Errorf("got the entry %+v", c)
	}
}

func TestAKeyThatGitHubHandsOutStaysInside(t *testing.T) {
	// Fails when: a step that may read a private repo gets the key that GitHub puts into the reply, whole or cut in two, or another text of the reply is changed
	reply := `{"name": "shop", "temp_clone_token" : "ABCSECRETDEF", "note": "a token=kept", "download_url":"https://raw.example/me/shop/main/a?token=ABCSECRETDEF","next":"https://raw.example/a?b=1\u0026token=ABCSECRETDEF","temp_clone_token":null,"last":"temp_clone_token"}`
	want := strings.ReplaceAll(reply, "ABCSECRETDEF", "************")
	marks := githubConnector{}.marks("api/v3/repos/me/shop")
	for size := 1; size < len(reply); size++ {
		s := newScrubber(standInKey)
		s.marks = marks
		var got strings.Builder
		for part := range slices.Chunk([]byte(reply), size) {
			got.Write(s.next(part))
		}
		got.Write(s.rest())
		if got.String() != want {
			t.Fatalf("in parts of %d: got %s", size, got.String())
		}
	}

	t.Setenv("STANDIN_KEY", standInKey)
	service := newOutsideService(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Location", "https://codeload.example/me/shop?token=ABCSECRETDEF")
		io.WriteString(w, reply) //nolint:errcheck
	})
	store := callStore(t)
	_, l := openGateway(t, store, `{"connections": {"forge": {"connector": "github", "url": "`+service.URL+`", "credential": "env://STANDIN_KEY", "acts": ["read"]}}}`,
		Grant{Connection: "forge", Acts: []string{"read"}, On: []string{"me/shop"}})
	_, body, header := callOut(t, "GET", l.ConnectionURL("forge")+"/api/v3/repos/me/shop", "", nil)
	if body != want || strings.Contains(header.Get("Location"), "SECRET") {
		t.Errorf("the step got %s and the header %q", body, header.Get("Location"))
	}
	if err := l.Close(); err != nil {
		t.Fatal(err)
	}
	kept, _, err := store.Body(outsideCalls(t, store, callRun)[0].Reply.Digest)
	if err != nil || string(kept) != want {
		t.Errorf("the store keeps %s, %v", kept, err)
	}
}
