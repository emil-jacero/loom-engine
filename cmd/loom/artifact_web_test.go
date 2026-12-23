package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/emil-jacero/loom-engine/internal/kernel"
	"github.com/emil-jacero/loom-engine/internal/kernel/testdata/ociregistry"
)

// The command tests of slice S5 of the change outside-kinds: a person
// captures a web page. Each test runs the command entry with a real store in
// a temporary LOOM_HOME, against a web server in the test process.

const (
	advisoryPage  = "<!DOCTYPE html>\n<title>CVE-2026-0001</title>\n<p>Fixed in 1.2.\xff\r\n\n"
	changedPage   = "<!DOCTYPE html>\n<title>CVE-2026-0001</title>\n<p>Fixed in 1.3.\n"
	captureOfPage = "loom:advisory@1 capture\n"
)

// webPage is what the site answers at a path. A status of zero is 200. With
// an empty media type the answer has no Content-Type at all.
type webPage struct {
	status    int
	mediaType string
	content   string
	location  string
}

// site is a web server on 127.0.0.1. A path with no page answers 404, and the
// path /never takes the call and never answers.
type site struct {
	*httptest.Server
	mu    sync.Mutex
	pages map[string]webPage
}

// startSite gives the commands an empty store, and starts a site with the
// page advisoryPage at /advisory.html. No proxy of the person is used.
func startSite(t *testing.T) *site {
	t.Helper()
	projectEnv(t)
	for _, name := range []string{"HTTP_PROXY", "HTTPS_PROXY", "ALL_PROXY", "http_proxy", "https_proxy", "all_proxy"} {
		t.Setenv(name, "")
	}
	t.Setenv("NO_PROXY", "*")
	t.Setenv("no_proxy", "*")
	s := &site{pages: map[string]webPage{}}
	s.put("/advisory.html", webPage{mediaType: "text/html", content: advisoryPage})
	s.Server = httptest.NewServer(http.HandlerFunc(s.serve))
	t.Cleanup(s.stop)
	return s
}

// stop ends the site. It may be called twice.
func (s *site) stop() {
	s.CloseClientConnections()
	s.Close()
}

func (s *site) put(path string, page webPage) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.pages[path] = page
}

func (s *site) serve(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path == "/never" {
		<-r.Context().Done()
		return
	}
	s.mu.Lock()
	page, ok := s.pages[r.URL.Path]
	s.mu.Unlock()
	if !ok {
		http.NotFound(w, r)
		return
	}
	w.Header()["Content-Type"] = nil // Go guesses one when the key is missing.
	if page.mediaType != "" {
		w.Header().Set("Content-Type", page.mediaType)
	}
	if page.location != "" {
		w.Header().Set("Location", page.location)
	}
	if page.status != 0 {
		w.WriteHeader(page.status)
	}
	io.WriteString(w, page.content)
}

// withWebLimits gives the commands a web reader with small limits for the
// rest of the test.
func withWebLimits(t *testing.T, r kernel.WebReader) {
	t.Helper()
	was := webReader
	t.Cleanup(func() { webReader = was })
	webReader = r
}

// addAdvisory adds the source as the artifact advisory, and checks what the
// command prints.
func addAdvisory(t *testing.T, source, want string, options ...string) {
	t.Helper()
	args := append([]string{"artifact", "add", "advisory", source, "-m", "The advisory."}, options...)
	if got := loom(t, args...); got != want {
		t.Errorf("the add of %s printed %q, want %q", source, got, want)
	}
}

// mustShow checks that loom artifact show prints this content and nothing
// else.
func mustShow(t *testing.T, arg, want string) {
	t.Helper()
	if got := loom(t, "artifact", "show", arg); got != want {
		t.Errorf("loom artifact show %s printed %q, want %q", arg, got, want)
	}
}

// mustHoldNoArtifactFile checks that the store holds no content.
func mustHoldNoArtifactFile(t *testing.T) {
	t.Helper()
	files, err := os.ReadDir(filepath.Join(os.Getenv("LOOM_HOME"), "artifacts"))
	if err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	if len(files) != 0 {
		t.Errorf("the folder of the artifacts holds %v, want nothing", files)
	}
}

func TestArtifactAddOfAWebPagePrintsTheCapture(t *testing.T) {
	// Scenario: A web page becomes a capture
	// Fails when: the add of a web page prints anything other than one line with the address, the number 1 and the word capture, or loom artifact show prints other bytes than the server sent
	s := startSite(t)
	addAdvisory(t, s.URL+"/advisory.html", captureOfPage)
	for _, arg := range []string{"advisory", "loom:advisory@1"} {
		mustShow(t, arg, advisoryPage)
	}
}

func TestArtifactAddOfAWebPageFollowsARedirect(t *testing.T) {
	// Scenario: A web page becomes a capture
	// Fails when: an add of an address that leads to another one is refused, holds the content or the media type of the redirect, or keeps another source than the address that the person typed
	s := startSite(t)
	s.put("/old", webPage{status: http.StatusMovedPermanently, location: "/advisory.html", mediaType: "text/plain", content: "The page has moved."})
	addAdvisory(t, s.URL+"/old", captureOfPage)
	mustShow(t, "advisory", advisoryPage)
	facts := factsOf(factsLines(t, "advisory"))
	if got, want := facts["loom.source"], s.URL+"/old"; got != want {
		t.Errorf("loom.source is %q, want %q", got, want)
	}
	if got := facts["loom.media_type"]; got != "text/html" {
		t.Errorf("loom.media_type is %q, want text/html", got)
	}
}

func TestOneArtifactHoldsRevisionsOfDifferentKinds(t *testing.T) {
	// Scenario: One artifact holds revisions of different kinds
	// Fails when: a local file or an OCI artifact cannot follow a capture, a capture cannot follow them, the number does not count on, or loom artifact show of one revision prints the content of another
	r := &ociregistry.Registry{}
	_, place := startApp(t, r)
	s := startSite(t)
	workDir(t)
	addAdvisory(t, s.URL+"/advisory.html", captureOfPage)
	addAdvisory(t, workFile(t, "notes.md", []byte(addedNotes)), "loom:advisory@2\n")
	addAdvisory(t, "oci://"+place+":1.2", "loom:advisory@3 oci "+ociregistry.AppDigest+"\n")
	addAdvisory(t, s.URL+"/advisory.html", "loom:advisory@4 capture\n")
	for arg, want := range map[string]string{
		"advisory@1": advisoryPage,
		"advisory@2": addedNotes,
		"advisory@3": ociregistry.App,
		"advisory@4": advisoryPage,
	} {
		mustShow(t, arg, want)
	}
	if source, ok := factsOf(factsLines(t, "advisory@2"))["loom.source"]; ok {
		t.Errorf("the local file after a capture has the source %q, want none", source)
	}
}

func TestArtifactFactsOfACapture(t *testing.T) {
	// Scenario: A capture shows its source
	// Fails when: loom artifact facts shows another storage kind than file, another source than the address as typed, a place, or another digest than that of the bytes
	s := startSite(t)
	source := s.URL + "/advisory.html?id=7&lang=en#top"
	addAdvisory(t, source, captureOfPage)
	facts := factsOf(factsLines(t, "advisory"))
	for name, want := range map[string]string{
		"loom.storage_kind": "file",
		"loom.source":       source,
		"loom.digest":       digestOf(advisoryPage),
	} {
		if got := facts[name]; got != want {
			t.Errorf("the fact %s is %q, want %q", name, got, want)
		}
	}
	if place, ok := facts["loom.place"]; ok {
		t.Errorf("the capture has the place %q, want none", place)
	}
}

func TestACaptureStaysWhenThePageChanges(t *testing.T) {
	// Scenario: A capture stays when the page changes
	// Fails when: loom artifact show reads the address again and prints the changed page
	s := startSite(t)
	addAdvisory(t, s.URL+"/advisory.html", captureOfPage)
	s.put("/advisory.html", webPage{mediaType: "text/html", content: changedPage})
	mustShow(t, "advisory", advisoryPage)
}

func TestACaptureIsReadAfterTheServerStopped(t *testing.T) {
	// Scenario: A capture of a page that is gone is still read
	// Fails when: loom artifact show or loom artifact facts of a capture needs the server
	s := startSite(t)
	addAdvisory(t, s.URL+"/advisory.html", captureOfPage)
	s.stop()
	mustShow(t, "advisory", advisoryPage)
	if got, want := factsOf(factsLines(t, "advisory"))["loom.source"], s.URL+"/advisory.html"; got != want {
		t.Errorf("loom.source is %q, want %q", got, want)
	}
}

func TestACaptureHasTheMediaTypeOfTheServer(t *testing.T) {
	// Scenario: The media type comes from the server
	// Fails when: the fact loom.media_type is not the value that the server names, such as one from the ending of the address, or is not application/octet-stream when the server names none
	for _, tc := range []struct{ name, named, want string }{
		{"with a charset", "text/html; charset=utf-8", "text/html; charset=utf-8"},
		{"another than the ending", "application/json", "application/json"},
		{"none", "", "application/octet-stream"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := startSite(t)
			s.put("/advisory.html", webPage{mediaType: tc.named, content: advisoryPage})
			addAdvisory(t, s.URL+"/advisory.html", captureOfPage)
			if got := mediaTypeOf(t, "advisory"); got != tc.want {
				t.Errorf("loom.media_type is %q, want %q", got, tc.want)
			}
		})
	}
}

func TestACaptureHasNoControlCharacterInItsMediaType(t *testing.T) {
	// Scenario: The media type of a page holds no control character
	// Fails when: loom artifact facts prints a character that changes the direction of the text in the media type that the server names, or loom artifact show prints the page without such a character in its content
	const page = "\x1b[2J<p>\u202eFixed in 1.2.\n"
	s := startSite(t)
	s.put("/advisory.html", webPage{mediaType: "text/ht\u202eml; charset=utf-8", content: page})
	addAdvisory(t, s.URL+"/advisory.html", captureOfPage)
	if got, want := mediaTypeOf(t, "advisory"), "text/html; charset=utf-8"; got != want {
		t.Errorf("loom.media_type is %q, want %q", got, want)
	}
	mustShow(t, "advisory", page)
}

func TestTheMediaTypeOptionWinsOverTheServer(t *testing.T) {
	// Scenario: The option wins over the server
	// Fails when: an add of a web page with --media-type keeps the media type that the server names, or the general one when it names none, or is refused as it is for a pointer
	for name, named := range map[string]string{"the server names one": "text/plain", "the server names none": ""} {
		t.Run(name, func(t *testing.T) {
			s := startSite(t)
			s.put("/advisory.html", webPage{mediaType: named, content: advisoryPage})
			addAdvisory(t, s.URL+"/advisory.html", captureOfPage, "--media-type", "text/markdown")
			if got := mediaTypeOf(t, "advisory"); got != "text/markdown" {
				t.Errorf("loom.media_type is %q, want text/markdown", got)
			}
		})
	}
}

func TestArtifactAddRefusesAPageThatIsNotFound(t *testing.T) {
	// Scenario: A page that is not found is refused
	// Fails when: an answer with the status 404 adds a revision or stores its content, or the message does not name the address and the status
	s := startSite(t)
	s.put("/gone.html", webPage{status: http.StatusNotFound, mediaType: "text/html", content: "<p>No such page."})
	address := s.URL + "/gone.html"
	refusal := sourceRefused(t, address)
	mustContain(t, "the message", refusal, address)
	// The port of the address can hold the number too.
	mustContain(t, "the message without the address", strings.ReplaceAll(refusal, address, ""), "404")
	mustHoldNoArtifactFile(t)
}

func TestARefusedCaptureKeepsTheRevisions(t *testing.T) {
	// Scenario: A page that is not found is refused
	// Fails when: a second add of a page that is gone adds a revision to an artifact that has one, or changes the one it has
	s := startSite(t)
	addAdvisory(t, s.URL+"/advisory.html", captureOfPage)
	s.put("/advisory.html", webPage{status: http.StatusNotFound, mediaType: "text/html", content: changedPage})
	mustContain(t, "the message", addRefused(t, "advisory", "advisory", s.URL+"/advisory.html", "-m", "The advisory again."), s.URL+"/advisory.html")
	mustShow(t, "advisory", advisoryPage)
}

func TestArtifactAddRefusesAnEmptyPage(t *testing.T) {
	// Scenario: A page with no content is refused
	// Fails when: a success with no bytes adds a revision, also with --media-type, or the message does not say that the page is empty
	for name, options := range map[string][]string{"plain": nil, "with a media type": {"--media-type", "text/plain"}} {
		t.Run(name, func(t *testing.T) {
			s := startSite(t)
			s.put("/advisory.html", webPage{mediaType: "text/html"})
			mustContain(t, "the message", sourceRefused(t, s.URL+"/advisory.html", options...), "empty", s.URL+"/advisory.html")
			mustHoldNoArtifactFile(t)
		})
	}
}

func TestArtifactAddRefusesAPageThatIsTooLarge(t *testing.T) {
	// Scenario: A page that is too large is refused
	// Fails when: a page of one byte more than the limit adds a revision or leaves a part of it in the store, or the message does not name the limit
	s := startSite(t)
	withWebLimits(t, kernel.WebReader{MaxBytes: 1 << 20})
	s.put("/advisory.html", webPage{mediaType: "text/plain", content: strings.Repeat("a", 1<<20+1)})
	mustContain(t, "the message", sourceRefused(t, s.URL+"/advisory.html"), "1 MiB", s.URL+"/advisory.html")
	mustHoldNoArtifactFile(t)
}

func TestArtifactAddEndsWhenTheServerDoesNotAnswer(t *testing.T) {
	// Scenario: A place that does not answer ends the add
	// Fails when: a server that takes the call and never answers holds the command past the limit, a revision is added, or the message does not name the address and the time
	s := startSite(t)
	withWebLimits(t, kernel.WebReader{Timeout: 200 * time.Millisecond})
	start := time.Now()
	refusal := sourceRefused(t, s.URL+"/never")
	if took := time.Since(start); took > 5*time.Second {
		t.Errorf("the add ended after %s, want an end at the limit of 200ms", took)
	}
	mustContain(t, "the message", refusal, s.URL+"/never", "time")
	mustHoldNoArtifactFile(t)
}

func TestArtifactAddOfAWebPageNeedsNoGit(t *testing.T) {
	// Scenario: A web page is added without git
	// Fails when: an add or a show of a web page fails because no git program is on the path
	s := startSite(t)
	t.Setenv("PATH", t.TempDir())
	addAdvisory(t, s.URL+"/advisory.html", captureOfPage)
	mustShow(t, "advisory", advisoryPage)
}

func TestArtifactAddOfTheSamePageChangesNothing(t *testing.T) {
	// Scenario: The same source with the same content changes nothing
	// Fails when: a second add of the same address with the same content and media type adds a revision, or does not say that nothing changed
	s := startSite(t)
	addAdvisory(t, s.URL+"/advisory.html", captureOfPage)
	if got := loom(t, "artifact", "add", "advisory", s.URL+"/advisory.html", "-m", "The advisory again."); !strings.Contains(got, "nothing changed") {
		t.Errorf("the second add printed %q, want that nothing changed", got)
	}
	if got := revisionCount(t, "advisory"); got != 1 {
		t.Errorf("the artifact has %d revisions, want 1", got)
	}
}

func TestArtifactAddOfAPageThatDiffersIsRevision2(t *testing.T) {
	// Scenario: The same source with the same content changes nothing
	// Fails when: an add is said to change nothing although the content, the media type, a fact or the address differs from the newest revision, such as when only the digest is compared
	for _, tc := range []struct {
		name    string
		page    webPage
		path    string
		options []string
		content string
	}{
		{"the content", webPage{mediaType: "text/html", content: changedPage}, "/advisory.html", nil, changedPage},
		{"the media type", webPage{mediaType: "text/plain", content: advisoryPage}, "/advisory.html", nil, advisoryPage},
		{"a fact", webPage{mediaType: "text/html", content: advisoryPage}, "/advisory.html", []string{"--fact", "cve=CVE-2026-0001"}, advisoryPage},
		{"the address", webPage{mediaType: "text/html", content: advisoryPage}, "/copy.html", nil, advisoryPage},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := startSite(t)
			addAdvisory(t, s.URL+"/advisory.html", captureOfPage)
			s.put(tc.path, tc.page)
			addAdvisory(t, s.URL+tc.path, "loom:advisory@2 capture\n", tc.options...)
			mustShow(t, "advisory@2", tc.content)
			mustShow(t, "advisory@1", advisoryPage)
			if got, want := factsOf(factsLines(t, "advisory@2"))["loom.source"], s.URL+tc.path; got != want {
				t.Errorf("loom.source of revision 2 is %q, want %q", got, want)
			}
		})
	}
}

func TestALocalFileWithTheBytesOfACaptureIsRevision2(t *testing.T) {
	// Scenario: One artifact holds revisions of different kinds
	// Fails when: a local file with the content and the media type of the capture before it is said to change nothing, although it has no source
	s := startSite(t)
	workDir(t)
	addAdvisory(t, s.URL+"/advisory.html", captureOfPage)
	addAdvisory(t, workFile(t, "advisory.html", []byte(advisoryPage)), "loom:advisory@2\n")
}
