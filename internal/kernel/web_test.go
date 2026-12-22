package kernel

import (
	"bytes"
	"compress/gzip"
	"context"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

// The tests of the web reader, slice S5 of the change outside-kinds: the
// bytes, the media type, the redirects, the limits and the failures. A web
// server in the test process stands in for the web.

const advisoryPage = "<!DOCTYPE html>\n<title>CVE-2026-0001</title>\n<p>Fixed in 1.2.\xff\r\n\n"

// noProxy keeps the proxy of the person who runs the tests out of reach.
func noProxy(t *testing.T) {
	t.Helper()
	for _, name := range []string{"HTTP_PROXY", "HTTPS_PROXY", "ALL_PROXY", "http_proxy", "https_proxy", "all_proxy"} {
		t.Setenv(name, "")
	}
	t.Setenv("NO_PROXY", "*")
	t.Setenv("no_proxy", "*")
}

// webServer starts a web server on 127.0.0.1 with these handlers by path, and
// returns the start of its addresses. A handler that waits for the end of its
// request ends with the test.
func webServer(t *testing.T, pages map[string]http.HandlerFunc) string {
	t.Helper()
	noProxy(t)
	mux := http.NewServeMux()
	for path, page := range pages {
		mux.HandleFunc(path, page)
	}
	server := httptest.NewServer(mux)
	t.Cleanup(func() {
		server.CloseClientConnections()
		server.Close()
	})
	return server.URL
}

// answer is a page with this status, media type and content. With an empty
// media type the answer has no Content-Type at all.
func answer(status int, mediaType, content string) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		setMediaType(w, mediaType)
		w.WriteHeader(status)
		io.WriteString(w, content)
	}
}

func setMediaType(w http.ResponseWriter, mediaType string) {
	if mediaType == "" {
		w.Header()["Content-Type"] = nil // Go guesses one when the key is missing.
		return
	}
	w.Header().Set("Content-Type", mediaType)
}

// redirect leads to the location, with a body and a media type of its own.
func redirect(status int, location string) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Location", location)
		w.Header().Set("Content-Type", "text/plain")
		w.WriteHeader(status)
		io.WriteString(w, "The page has moved.")
	}
}

// readContext ends a read that its own limit does not end, so that a wrong
// reader fails the test and does not hang it.
func readContext(t *testing.T) context.Context {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	t.Cleanup(cancel)
	return ctx
}

// mustReadPage checks that the address gives this content and media type.
func mustReadPage(t *testing.T, r WebReader, address, content, mediaType string) {
	t.Helper()
	got, gotType, err := r.Read(readContext(t), address)
	if err != nil {
		t.Fatalf("Read of %s: %v", address, err)
	}
	if string(got) != content {
		t.Errorf("the content of %s has %d bytes and starts with %.80q, want %d bytes that start with %.80q", address, len(got), got, len(content), content)
	}
	if gotType != mediaType {
		t.Errorf("the media type of %s is %q, want %q", address, gotType, mediaType)
	}
}

// pageRefused checks that a read of the address fails, gives no content and
// names the address as typed. It returns the error text without that address,
// whose port could hold the number that a test looks for.
func pageRefused(t *testing.T, r WebReader, address string) string {
	t.Helper()
	got, _, err := r.Read(readContext(t), address)
	if err == nil {
		t.Fatalf("Read of %s gives %d bytes that start with %.80q, want an error", address, len(got), got)
	}
	if len(got) != 0 {
		t.Errorf("the refused read of %s returns %d bytes too", address, len(got))
	}
	if !strings.Contains(err.Error(), address) {
		t.Errorf("the message %q does not name the address %s", err, address)
	}
	return strings.ReplaceAll(err.Error(), address, "<address>")
}

func TestWebReaderReadsThePageByteForByte(t *testing.T) {
	// Scenario: A web page becomes a capture
	// Fails when: the content is not the bytes that the server sent, such as with the bytes that are no UTF-8 or the empty line at the end changed, or a query is not sent
	host := webServer(t, map[string]http.HandlerFunc{
		"/advisory.html": func(w http.ResponseWriter, r *http.Request) {
			if r.URL.RawQuery != "id=7&lang=en" {
				http.Error(w, "another query", http.StatusBadRequest)
				return
			}
			answer(http.StatusOK, "text/html", advisoryPage)(w, r)
		},
	})
	mustReadPage(t, WebReader{Timeout: 5 * time.Second, MaxBytes: 1 << 20}, host+"/advisory.html?id=7&lang=en", advisoryPage, "text/html")
}

func TestWebReaderWithNoLimitsSetReadsALargePage(t *testing.T) {
	// Scenario: A web page becomes a capture
	// Fails when: a field of zero means a limit of zero, or a page gets the limit of 4 MiB that the record of a pointer has
	content := strings.Repeat("a", 4<<20+1)
	host := webServer(t, map[string]http.HandlerFunc{"/page": answer(http.StatusOK, "text/plain", content)})
	mustReadPage(t, WebReader{}, host+"/page", content, "text/plain")
}

func TestWebReaderWaitsForTheWholePage(t *testing.T) {
	// Scenario: A web page becomes a capture
	// Fails when: a page that comes in parts within the time limit is cut after its first part, or is refused
	host := webServer(t, map[string]http.HandlerFunc{
		"/page": func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "text/plain")
			io.WriteString(w, "The first part. ")
			w.(http.Flusher).Flush()
			time.Sleep(100 * time.Millisecond)
			io.WriteString(w, "The second part.")
		},
	})
	mustReadPage(t, WebReader{Timeout: 5 * time.Second}, host+"/page", "The first part. The second part.", "text/plain")
}

func TestWebReaderReadsThePageOfAServerThatCompresses(t *testing.T) {
	// Scenario: A web page becomes a capture
	// Fails when: the reader asks for a compressed answer and gives the compressed bytes in place of the page
	host := webServer(t, map[string]http.HandlerFunc{"/page": compressed(advisoryPage)})
	mustReadPage(t, WebReader{}, host+"/page", advisoryPage, "text/html")
}

// compressed sends the content in gzip to a client that asks for it, and as
// it is to every other client.
func compressed(content string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		if !strings.Contains(r.Header.Get("Accept-Encoding"), "gzip") {
			io.WriteString(w, content)
			return
		}
		w.Header().Set("Content-Encoding", "gzip")
		z := gzip.NewWriter(w)
		io.WriteString(z, content)
		z.Close()
	}
}

func TestWebReaderRefusesAPageThatIsCutOff(t *testing.T) {
	// Scenario: A web page becomes a capture
	// Fails when: the connection breaks before the end of the page, and the part that came is taken as the page
	host := webServer(t, map[string]http.HandlerFunc{
		"/length": func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Length", "100")
			io.WriteString(w, "The start.")
		},
		"/no-length": func(w http.ResponseWriter, _ *http.Request) {
			io.WriteString(w, "The start.")
			w.(http.Flusher).Flush()
			panic(http.ErrAbortHandler)
		},
	})
	for _, path := range []string{"/length", "/no-length"} {
		t.Run(path, func(t *testing.T) {
			pageRefused(t, WebReader{Timeout: 5 * time.Second}, host+path)
		})
	}
}

func TestWebReaderGivesTheMediaTypeOfTheServer(t *testing.T) {
	// Scenario: The media type comes from the server
	// Fails when: the media type is not the one that the server names, such as one without its charset, one guessed from the content or from the ending of the address, or something other than application/octet-stream when the server names none
	for _, tc := range []struct{ name, named, want string }{
		{"with a charset", "text/html; charset=utf-8", "text/html; charset=utf-8"},
		{"another than the content looks like", "text/markdown", "text/markdown"},
		{"none", "", "application/octet-stream"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			host := webServer(t, map[string]http.HandlerFunc{"/advisory.html": answer(http.StatusOK, tc.named, advisoryPage)})
			mustReadPage(t, WebReader{}, host+"/advisory.html", advisoryPage, tc.want)
		})
	}
}

func TestWebReaderFollowsARedirect(t *testing.T) {
	// Scenario: A web page becomes a capture
	// Fails when: a redirect of any kind is refused, or the content or the media type is that of the redirect and not that of the page it leads to
	for _, status := range []int{301, 302, 303, 307, 308} {
		t.Run(strconv.Itoa(status), func(t *testing.T) {
			pages := map[string]http.HandlerFunc{
				"/new/advisory.html": answer(http.StatusOK, "text/html", advisoryPage),
				"/new/old.html":      redirect(status, "advisory.html"),
			}
			host := webServer(t, pages)
			mustReadPage(t, WebReader{}, host+"/new/old.html", advisoryPage, "text/html")
			other := webServer(t, map[string]http.HandlerFunc{"/": redirect(status, host+"/new/old.html")})
			mustReadPage(t, WebReader{}, other+"/moved", advisoryPage, "text/html")
		})
	}
}

// hopServer starts a web server on which /hop/<n> redirects n times before it
// gives the advisory page.
func hopServer(t *testing.T) string {
	t.Helper()
	return webServer(t, map[string]http.HandlerFunc{
		"/hop/{n}": func(w http.ResponseWriter, r *http.Request) {
			n, err := strconv.Atoi(r.PathValue("n"))
			switch {
			case err != nil || n < 0:
				http.NotFound(w, r)
			case n == 0:
				answer(http.StatusOK, "text/html", advisoryPage)(w, r)
			default:
				redirect(http.StatusFound, "/hop/"+strconv.Itoa(n-1))(w, r)
			}
		},
	})
}

func TestWebReaderReadsAPageBehindTenRedirects(t *testing.T) {
	// Scenario: A page behind ten redirects is read
	// Fails when: the tenth redirect is refused, such as when the first request is counted as a redirect
	mustReadPage(t, WebReader{}, hopServer(t)+"/hop/10", advisoryPage, "text/html")
}

func TestWebReaderRefusesAPageBehindElevenRedirects(t *testing.T) {
	// Scenario: A page behind eleven redirects is refused
	// Fails when: the eleventh redirect is followed, or the message does not name the limit of ten or the address that was typed
	message := pageRefused(t, WebReader{}, hopServer(t)+"/hop/11")
	if want := "the page was redirected more than 10 times"; !strings.Contains(message, want) {
		t.Errorf("the message %q does not hold %q", message, want)
	}
}

func TestWebReaderEndsAnEndlessRedirect(t *testing.T) {
	// Scenario: A place that does not answer ends the add
	// Fails when: a page that leads to itself, or to a new address each time, is followed past the time limit, or the message does not name the address that was typed
	host := webServer(t, map[string]http.HandlerFunc{
		"/self": redirect(http.StatusFound, "/self"),
		"/next": func(w http.ResponseWriter, r *http.Request) {
			n, _ := strconv.Atoi(r.URL.Query().Get("n"))
			redirect(http.StatusFound, "/next?n="+strconv.Itoa(n+1))(w, r)
		},
	})
	for _, path := range []string{"/self", "/next"} {
		t.Run(path, func(t *testing.T) {
			start := time.Now()
			pageRefused(t, WebReader{Timeout: time.Second}, host+path)
			if took := time.Since(start); took > 5*time.Second {
				t.Errorf("the read ended after %s, want an end at the limit of 1s", took)
			}
		})
	}
}

func TestWebReaderFollowsNoRedirectOutOfTheWeb(t *testing.T) {
	// Scenario: A web page becomes a capture
	// Fails when: a redirect to an address that is no web address is read, such as a file of the computer, or the message holds the content of that file
	const kept = "The file of the person."
	file := filepath.Join(t.TempDir(), "notes.txt")
	if err := os.WriteFile(file, []byte(kept), 0o600); err != nil {
		t.Fatal(err)
	}
	target := webServer(t, map[string]http.HandlerFunc{"/": answer(http.StatusOK, "text/plain", kept)})
	for _, tc := range []struct{ name, location string }{
		{"file", "file://" + file},
		{"file in capital letters", "FILE://" + file},
		{"file on localhost", "file://localhost" + file},
		{"ftp", "ftp://" + strings.TrimPrefix(target, "http://") + "/notes.txt"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			host := webServer(t, map[string]http.HandlerFunc{"/page": redirect(http.StatusFound, tc.location)})
			if message := pageRefused(t, WebReader{Timeout: 5 * time.Second}, host+"/page"); strings.Contains(message, kept) {
				t.Errorf("the message %q holds the content of the file", message)
			}
		})
	}
}

func TestWebReaderNamesTheCauseBehindAHarmlessAtSign(t *testing.T) {
	// Scenario: A page behind eleven redirects is refused
	// Fails when: a redirect leads to an address with an at sign that is no part of a login, and the message of a later failure names the at sign and not the cause
	closed := closedAddress(t)
	for _, tc := range []struct{ name, location, want string }{
		{"too many redirects, in the path", "/@me/page", "the page was redirected more than 10 times"},
		{"too many redirects, in the query", "/page?to=me@mail.example", "the page was redirected more than 10 times"},
		{"a server that is down, in the path", closed + "/@me/page", "connection refused"},
		{"a server that is down, in the query", closed + "/page?to=me@mail.example", "connection refused"},
		{"another scheme, in the path", "ftp://127.0.0.1/@me/page", "not http or https"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			// Each page of the server leads to the location, so a location on
			// the server itself has no end.
			host := webServer(t, map[string]http.HandlerFunc{"/": redirect(http.StatusFound, tc.location)})
			mustSay(t, pageRefused(t, WebReader{Timeout: 5 * time.Second}, host+"/start"), tc.want)
		})
	}
}

func TestWebReaderPrintsNoLoginOfARedirect(t *testing.T) {
	// Scenario: A password in a source is refused
	// Fails when: a redirect names an address with a login, and the message of the failure prints the user name or a part of the password, or does not name the address that was typed
	target := strings.TrimPrefix(webServer(t, map[string]http.HandlerFunc{
		"/": http.NotFound,
		"/loop": func(w http.ResponseWriter, r *http.Request) {
			redirect(http.StatusFound, "http://eve-login:eve-password@"+r.Host+"/loop")(w, r)
		},
	}), "http://")
	closed := strings.TrimPrefix(closedAddress(t), "http://")
	for _, tc := range []struct{ name, location string }{
		{"a page that is not found", "http://eve-login:eve-password@" + target + "/page"},
		{"a user name alone", "http://eve-login@" + target + "/page"},
		{"a server that is down", "http://eve-login:eve-password@" + closed + "/page"},
		{"another scheme", "ftp://eve-login:eve-password@" + target + "/page"},
		{"a port that is no number", "http://eve-login:eve-password@127.0.0.1:port/page"},
		{"a broken percent form", "http://eve-login:eve%zz-password@" + target + "/page"},
		{"a slash in the password", "http://eve-login:eve/-password@" + target + "/page"},
		{"a space in the password", "http://eve-login:eve -password@" + target + "/page"},
		{"no scheme", "//eve-login:eve-password@" + closed + "/page"},
		{"no scheme and a broken percent form", "//eve-login:eve%zz-password@" + target + "/page"},
		{"no scheme and no slashes", "eve-login:eve-password@" + target + "/page"},
		{"too many redirects", "http://eve-login:eve-password@" + target + "/loop"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			host := webServer(t, map[string]http.HandlerFunc{"/page": redirect(http.StatusFound, tc.location)})
			message := pageRefused(t, WebReader{Timeout: 5 * time.Second}, host+"/page")
			// An error of Go can repeat the end of a broken address alone, such
			// as the port ":eve" or the percent form "%zz".
			for _, part := range []string{"eve-login", "-password", ":eve", "%zz"} {
				if strings.Contains(message, part) {
					t.Errorf("the message %q holds %q of the login", message, part)
				}
			}
		})
	}
}

func TestWebReaderSendsNoLoginOfARedirect(t *testing.T) {
	// Scenario: A password in a source is refused
	// Fails when: a redirect names an address with a login, and the reader sends that login and gives the page that needs it
	target := webServer(t, map[string]http.HandlerFunc{
		"/private": func(w http.ResponseWriter, r *http.Request) {
			if _, _, ok := r.BasicAuth(); !ok {
				http.Error(w, "a login is needed", http.StatusUnauthorized)
				return
			}
			answer(http.StatusOK, "text/plain", "The private page.")(w, r)
		},
	})
	host := webServer(t, map[string]http.HandlerFunc{
		"/page": redirect(http.StatusFound, "http://eve-login:eve-password@"+strings.TrimPrefix(target, "http://")+"/private"),
	})
	pageRefused(t, WebReader{Timeout: 5 * time.Second}, host+"/page")
}

func TestWebReaderRefusesAnAnswerThatIsNoSuccess(t *testing.T) {
	// Scenario: A page that is not found is refused
	// Fails when: an answer with a status outside 200 to 299 gives its content, or the message does not name the address and the status
	host := webServer(t, map[string]http.HandlerFunc{
		"/300":       answer(300, "text/html", advisoryPage),
		"/302":       answer(302, "text/html", advisoryPage), // It names no address to go to.
		"/400":       answer(400, "text/html", advisoryPage),
		"/404":       answer(404, "text/html", advisoryPage),
		"/404-empty": answer(404, "text/html", ""),
		"/500":       answer(500, "text/html", advisoryPage),
	})
	for _, tc := range []struct{ path, status string }{
		{"/300", "300"}, {"/302", "302"}, {"/400", "400"}, {"/404", "404"}, {"/404-empty", "404"}, {"/500", "500"},
	} {
		t.Run(tc.path, func(t *testing.T) {
			mustSay(t, pageRefused(t, WebReader{Timeout: 5 * time.Second}, host+tc.path), tc.status)
		})
	}
}

func TestWebReaderTakesEverySuccess(t *testing.T) {
	// Scenario: A page that is not found is refused
	// Fails when: an answer with a status from 200 to 299 and with content is refused
	for _, status := range []int{200, 203, 299} {
		t.Run(strconv.Itoa(status), func(t *testing.T) {
			host := webServer(t, map[string]http.HandlerFunc{"/page": answer(status, "text/html", advisoryPage)})
			mustReadPage(t, WebReader{}, host+"/page", advisoryPage, "text/html")
		})
	}
}

func TestWebReaderRefusesAPageWithNoContent(t *testing.T) {
	// Scenario: A page with no content is refused
	// Fails when: a success with no bytes is taken, with or without a length in the answer, or the message does not say that the page is empty
	host := webServer(t, map[string]http.HandlerFunc{
		"/length":     answer(http.StatusOK, "text/html", ""),
		"/no-length":  func(w http.ResponseWriter, _ *http.Request) { w.(http.Flusher).Flush() },
		"/no-content": func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) },
	})
	for _, path := range []string{"/length", "/no-length", "/no-content"} {
		t.Run(path, func(t *testing.T) {
			mustSay(t, pageRefused(t, WebReader{Timeout: 5 * time.Second}, host+path), "empty")
		})
	}
}

func TestWebReaderTakesAPageOfOneByte(t *testing.T) {
	// Scenario: A page with no content is refused
	// Fails when: a page of one byte, such as one empty line, is refused as empty
	host := webServer(t, map[string]http.HandlerFunc{"/page": answer(http.StatusOK, "text/plain", "\n")})
	mustReadPage(t, WebReader{}, host+"/page", "\n", "text/plain")
}

// sized sends a page of n bytes, with or without its length in the answer.
func sized(n int, length bool) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/plain")
		if length {
			w.Header().Set("Content-Length", strconv.Itoa(n))
		} else {
			w.(http.Flusher).Flush()
		}
		w.Write(bytes.Repeat([]byte("a"), n))
	}
}

func TestWebReaderRefusesAPageOverTheLimit(t *testing.T) {
	// Scenario: A page that is too large is refused
	// Fails when: a page of one byte more than the limit is taken or is cut to the limit, with or without a length in the answer, compressed bytes are counted in place of the content, or the message does not name the limit
	const limit = 1 << 20
	for _, tc := range []struct {
		name string
		page http.HandlerFunc
	}{
		{"with a length", sized(limit+1, true)},
		{"with no length", sized(limit+1, false)},
		{"compressed", compressed(strings.Repeat("a", limit+1))},
	} {
		t.Run(tc.name, func(t *testing.T) {
			host := webServer(t, map[string]http.HandlerFunc{"/page": tc.page})
			mustSay(t, pageRefused(t, WebReader{Timeout: 5 * time.Second, MaxBytes: limit}, host+"/page"), "1 MiB")
		})
	}
}

func TestWebReaderTakesAPageAtTheLimit(t *testing.T) {
	// Scenario: A page that is too large is refused
	// Fails when: a page of exactly the limit is refused or cut, with or without a length in the answer
	const limit = 1 << 20
	for name, length := range map[string]bool{"with a length": true, "with no length": false} {
		t.Run(name, func(t *testing.T) {
			host := webServer(t, map[string]http.HandlerFunc{"/page": sized(limit, length)})
			mustReadPage(t, WebReader{Timeout: 5 * time.Second, MaxBytes: limit}, host+"/page", strings.Repeat("a", limit), "text/plain")
		})
	}
}

func TestWebReaderStopsAtTheLimitOfAPageWithNoEnd(t *testing.T) {
	// Scenario: A page that is too large is refused
	// Fails when: the reader waits for the end of a page before it looks at the size, so that a server that never ends its page is stopped by the time and not by the limit of the size
	host := webServer(t, map[string]http.HandlerFunc{
		"/page": func(w http.ResponseWriter, r *http.Request) {
			sized(8<<20, false)(w, r)
			w.(http.Flusher).Flush()
			<-r.Context().Done()
		},
	})
	mustSay(t, pageRefused(t, WebReader{Timeout: 3 * time.Second, MaxBytes: 1 << 20}, host+"/page"), "1 MiB")
}

func TestWebReaderEndsAtTheTimeLimit(t *testing.T) {
	// Scenario: A place that does not answer ends the add
	// Fails when: a server that never answers, that stops after the first bytes or that sends one byte at a time holds the read past the limit, the bytes that came are given, or the message does not name the address and the time
	hang := func(_ http.ResponseWriter, r *http.Request) { <-r.Context().Done() }
	host := webServer(t, map[string]http.HandlerFunc{
		"/never": hang,
		"/first-bytes": func(w http.ResponseWriter, r *http.Request) {
			io.WriteString(w, "The start.")
			w.(http.Flusher).Flush()
			hang(w, r)
		},
		"/first-bytes-with-length": func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Length", "100")
			io.WriteString(w, "The start.")
			w.(http.Flusher).Flush()
			hang(w, r)
		},
		"/byte-by-byte": func(w http.ResponseWriter, r *http.Request) {
			for r.Context().Err() == nil {
				io.WriteString(w, "a")
				w.(http.Flusher).Flush()
				time.Sleep(20 * time.Millisecond)
			}
		},
		"/redirect": redirect(http.StatusFound, "/never"),
	})
	for _, path := range []string{"/never", "/first-bytes", "/first-bytes-with-length", "/byte-by-byte", "/redirect"} {
		t.Run(path, func(t *testing.T) {
			start := time.Now()
			mustSay(t, pageRefused(t, WebReader{Timeout: 200 * time.Millisecond}, host+path), "time")
			if took := time.Since(start); took < 200*time.Millisecond || took > 5*time.Second {
				t.Errorf("the read ended after %s, want an end at the limit of 200ms", took)
			}
		})
	}
}

func TestWebReaderNamesAnAddressThatLeadsToNoServer(t *testing.T) {
	// Scenario: A place that does not answer ends the add
	// Fails when: an address with no server behind it, or one that is no web address, gives a page or stops the program, or the message does not name the address
	noProxy(t)
	for _, tc := range []struct{ name, address string }{
		{"a server that is down", closedAddress(t) + "/page"},
		{"no host", "http:///page"},
		{"a port that is too high", "http://127.0.0.1:99999/page"},
		{"a broken percent form", "http://127.0.0.1/%zz"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			pageRefused(t, WebReader{Timeout: 5 * time.Second}, tc.address)
		})
	}
}

func TestWebReaderRefusesAServerThatCannotProveItsName(t *testing.T) {
	// Scenario: A web page becomes a capture
	// Fails when: a page over https is taken although the certificate of the server is signed by nobody that the computer trusts
	noProxy(t)
	server := httptest.NewUnstartedServer(answer(http.StatusOK, "text/html", advisoryPage))
	server.Config.ErrorLog = log.New(io.Discard, "", 0)
	server.StartTLS()
	t.Cleanup(server.Close)
	mustSay(t, pageRefused(t, WebReader{Timeout: 5 * time.Second}, server.URL+"/page"), "certificate")
}
