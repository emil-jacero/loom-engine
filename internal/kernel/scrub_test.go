package kernel

import (
	"encoding/base64"
	"html"
	"net/url"
	"strings"
	"testing"
)

// A service can send the credential back in another spelling than the plain
// one, and the caller would only have to read it back.
func TestTheScrubberFindsAKeyInEachSpelling(t *testing.T) {
	// Fails when: the scrubber leaves a usual spelling of the key in a reply, such as base64 with no padding or a slash with a backslash before it
	const key = `ab/cd+ef~gh?ij>kl<mn&op'q"r==` // each character that some spelling changes
	basic := base64.StdEncoding.EncodeToString([]byte("me:" + key))
	lower := func(s string) string {
		for _, c := range "/+?><&'\"=" {
			up := url.QueryEscape(string(c))
			s = strings.ReplaceAll(s, up, strings.ToLower(up))
		}
		return s
	}
	jsText := strings.ReplaceAll(key, `"`, `\"`)
	for name, sent := range map[string]string{
		"plain":                             key,
		"base64":                            base64.StdEncoding.EncodeToString([]byte(key)),
		"base64 with no padding":            base64.RawStdEncoding.EncodeToString([]byte(key)),
		"base64 for a URL":                  base64.URLEncoding.EncodeToString([]byte(key)),
		"base64 for a URL, with no padding": base64.RawURLEncoding.EncodeToString([]byte(key)),
		"in a query":                        url.QueryEscape(key),
		"in a query, in lowercase":          lower(url.QueryEscape(key)),
		"in a path":                         url.PathEscape(key),
		"in a path, in lowercase":           lower(url.PathEscape(key)),
		"by encodeURIComponent":             strings.ReplaceAll(url.QueryEscape(key), "%27", "'"),
		"in JSON":                           jsText,
		"in JSON of Go":                     strings.NewReplacer("<", `\u003c`, ">", `\u003e`, "&", `\u0026`).Replace(jsText),
		"in JSON of PHP":                    strings.ReplaceAll(jsText, "/", `\/`),
		"in HTML":                           html.EscapeString(key),
		"in HTML, by name":                  strings.ReplaceAll(html.EscapeString(key), "&#34;", "&quot;"),
		"the login":                         basic,
		"the login in JSON of PHP":          strings.ReplaceAll(basic, "/", `\/`),
		"the login in a query":              url.QueryEscape(basic),
		"the login with no padding":         strings.TrimRight(basic, "="),
	} {
		t.Run(name, func(t *testing.T) {
			s := newScrubber(key, basic)
			got := string(s.next([]byte("<<"+sent+">>"))) + string(s.rest())
			if want := "<<" + strings.Repeat("*", len(sent)) + ">>"; got != want {
				t.Errorf("%s\ncame out as\n%s", sent, got)
			}
		})
	}
}
