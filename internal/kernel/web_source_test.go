package kernel

import "testing"

// The unit tests of the source text, slice S5 of the change outside-kinds: a
// source that starts with https:// or http:// is a web page.

func TestParseSourceReadsAWebPage(t *testing.T) {
	// Scenario: A web page becomes a capture
	// Fails when: a source that starts with https:// or http:// is read as another kind than a web page, its text is not the text as typed, or it gets a place or a name
	for _, tc := range []struct{ name, text string }{
		{"https", "https://web.example/advisory.html"},
		{"http", "http://web.example/advisory.html"},
		{"a port", "http://127.0.0.1:8080/advisory.html"},
		{"no path", "https://web.example"},
		{"a query and a fragment", "https://web.example/advisory?id=7&lang=en#top"},
		{"an at sign in the path", "https://web.example/tool.git@main"},
		{"a path that names a tag", "https://web.example/charts/app:1.2"},
		{"a percent form", "https://web.example/a%20b"},
		{"1000 characters", filled("https://web.example/", "a", "", 1000)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := ParseSource(tc.text)
			if err != nil {
				t.Fatalf("ParseSource(%q): %v", tc.text, err)
			}
			if want := (Source{Type: SourceWeb, Text: tc.text}); got != want {
				t.Errorf("ParseSource(%q) is %+v, want %+v", tc.text, got, want)
			}
		})
	}
}
