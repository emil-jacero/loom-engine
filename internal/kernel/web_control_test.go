package kernel

import (
	"crypto/tls"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"unicode"

	"github.com/emil-jacero/loom-engine/internal/kernel/testdata/ociregistry"
)

// The tests for a control character that a web server or a registry sends. In a
// terminal, such a character can clear the screen or change what stands on it.

// control is a control character, a terminal code or a character that changes
// the direction of the text. All of a code must go, and not only its start.
type control struct{ name, text string }

// Go refuses a header with one of asciiControls, but for a tab, before Loom
// sees it. A certificate and a line of git can hold each of them. A header can
// hold each of wideControls.
var (
	asciiControls = []control{
		{"a code that clears the screen", "\x1b[2J"},
		{"a code for a colour", "\x1b[31m"},
		{"a code with two numbers", "\x1b[1;31m"},
		{"a bell", "\a"},
		{"a DEL", "\x7f"},
		{"a carriage return", "\r"},
		{"a tab", "\t"},
	}
	// The characters for the direction are the edges of each range of the
	// property Bidi_Control of Unicode.
	wideControls = []control{
		{"a code that starts with a C1 control", "\u009b2J"},
		{"a C1 control", "\u0085"},
		{"the direction mark U+061C", "\u061c"},
		{"the direction mark U+200E", "\u200e"},
		{"the direction mark U+200F", "\u200f"},
		{"the direction embedding U+202A", "\u202a"},
		{"the direction override U+202E", "\u202e"},
		{"the direction isolate U+2066", "\u2066"},
		{"the direction isolate U+2069", "\u2069"},
	}
	controls = slices.Concat(asciiControls, wideControls)
)

// holdsControl says whether a text holds a control character or a character
// that changes the direction of the text.
func holdsControl(text string) bool {
	return strings.ContainsFunc(text, func(r rune) bool {
		return unicode.IsControl(r) || unicode.Is(unicode.Bidi_Control, r)
	})
}

// mustHoldWords checks that a message holds no control character and holds
// these words. A space may stand for a tab, so no space counts.
func mustHoldWords(t *testing.T, message, words string) {
	t.Helper()
	if holdsControl(message) {
		t.Errorf("the message holds a control character: %q", message)
	}
	if !strings.Contains(strings.ReplaceAll(message, " ", ""), words) {
		t.Errorf("the message is %q, want %q in it", message, words)
	}
}

func TestWebReaderRepeatsNoControlCharacterOfACertificate(t *testing.T) {
	// Scenario: The error of a web page holds no control character
	// Fails when: a web server sends a certificate for a name with a control character or a terminal code in it, and the message holds the character, a rest of the code such as "[2J", or not the words of the name
	noProxy(t)
	for _, c := range asciiControls {
		t.Run(c.name, func(t *testing.T) {
			server := httptest.NewUnstartedServer(answer(http.StatusOK, "text/html", advisoryPage))
			server.Config.ErrorLog = log.New(io.Discard, "", 0)
			server.TLS = &tls.Config{Certificates: []tls.Certificate{
				certificate(t, filepath.Join(t.TempDir(), "cert.pem"), []string{"tools" + c.text + ".example"}),
			}}
			server.StartTLS()
			defer server.Close()
			// Go names the names of a certificate only for a call by a name.
			address := strings.Replace(server.URL, "127.0.0.1", "localhost", 1) + "/page"
			mustHoldWords(t, pageRefused(t, WebReader{}, address), "tools.example")
		})
	}
}

func TestWebReaderRepeatsNoControlCharacterOfARedirect(t *testing.T) {
	// Scenario: The error of a web page holds no control character
	// Fails when: a page leads to an address with a control character or a character for the direction of the text in its host, no server answers there, and the message holds the character, a rest of a code, or not the words of the host
	_, port, _ := strings.Cut(strings.TrimPrefix(closedAddress(t), "http://"), ":")
	for _, c := range wideControls {
		t.Run(c.name, func(t *testing.T) {
			// The zone of an address can hold any word, and no name is looked up.
			location := "http://[::1%25to" + c.text + "ols]:" + port + "/page"
			host := webServer(t, map[string]http.HandlerFunc{"/page": redirect(http.StatusFound, location)})
			mustHoldWords(t, pageRefused(t, WebReader{}, host+"/page"), "[::1%tools]")
		})
	}
}

// controlPage is a page whose content holds characters that no message and no
// fact may hold.
const controlPage = "\x1b[2J<p>\u202eFixed in 1.2.\u2069\a\r\n"

func TestWebReaderGivesAMediaTypeWithNoControlCharacter(t *testing.T) {
	// Scenario: The media type of a page holds no control character
	// Fails when: the server names a media type with a control character or a character for the direction of the text in it, and the media type holds the character or a rest of a code, loses a word, or is not application/octet-stream when nothing else is left, or the content of the page is changed
	for _, c := range wideControls {
		for _, tc := range []struct{ name, named, want string }{
			{"in a media type", "text/ht" + c.text + "ml; charset=utf-8", "text/html; charset=utf-8"},
			{"alone", c.text, "application/octet-stream"},
		} {
			t.Run(tc.name+"/"+c.name, func(t *testing.T) {
				host := webServer(t, map[string]http.HandlerFunc{"/page": answer(http.StatusOK, tc.named, controlPage)})
				mustReadPage(t, WebReader{}, host+"/page", controlPage, tc.want)
			})
		}
	}
}

func TestWebReaderGivesAMediaTypeWithNoTab(t *testing.T) {
	// Scenario: The media type of a page holds no control character
	// Fails when: the server names a media type with a tab before its charset, and the media type holds the tab or loses a word
	host := webServer(t, map[string]http.HandlerFunc{"/page": answer(http.StatusOK, "text/html;\tcharset=utf-8", controlPage)})
	_, got, err := WebReader{}.Read(readContext(t), host+"/page")
	if err != nil {
		t.Fatal(err)
	}
	// A space may stand for the tab, or nothing.
	if got != "text/html; charset=utf-8" && got != "text/html;charset=utf-8" {
		t.Errorf("the media type is %q, want text/html; charset=utf-8, with or without the space", got)
	}
}

func TestWebReaderKeepsTheOtherCharactersOfAMediaType(t *testing.T) {
	// Scenario: The media type of a page holds no control character
	// Fails when: a character that is no control character and does not change the direction of the text is taken out too, such as a Hebrew letter, or U+200D and U+2010, which stand beside the direction marks
	const named = "text/html; title=\u05d0\u200d\u05d1\u2010\u00e5"
	host := webServer(t, map[string]http.HandlerFunc{"/page": answer(http.StatusOK, named, controlPage)})
	mustReadPage(t, WebReader{}, host+"/page", controlPage, named)
}

func TestOCIKindRepeatsNoControlCharacterOfACertificate(t *testing.T) {
	// Scenario: The error of a web page holds no control character
	// Fails when: a registry sends a certificate for a name with a terminal code in it, and the message repeats that name
	ociregistry.NoLogins(t)
	p := newProxy(t, map[string]http.Handler{"tools\x1b[2J.example": http.NotFoundHandler()})
	message := p.resolve(t, "oci://registry.example/charts/app:1.2")
	mustSay(t, message, "refused: ", "registry.example/charts/app", "certificate")
	if holdsControl(message) {
		t.Errorf("the message holds a control character: %q", message)
	}
}
