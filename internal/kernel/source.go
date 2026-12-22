package kernel

import "strings"

// SourceType says what kind of thing a source names.
type SourceType string

const (
	SourceFile SourceType = "file"
	SourceWeb  SourceType = "web"
	SourceGit  SourceType = "git"
	SourceOCI  SourceType = "oci"
)

// Source is what a person typed after the name in loom artifact add. Text is
// the text as typed. Place and Ref are empty for a file and a web page.
type Source struct {
	Type  SourceType
	Text  string
	Place string
	Ref   string
}

// gitStarts are the starts of a git source.
var gitStarts = []string{"git+https://", "git+http://", "git+ssh://", "git+file://"}

// ParseSource reads what a person typed. A text that starts as a git source
// is one: its place is the address without git+ and without the name, and its
// name is the text after the last @ of the path. Every other text is a local
// file. It makes no call and reads no file.
func ParseSource(text string) (Source, error) {
	for _, start := range gitStarts {
		if !strings.HasPrefix(text, start) {
			continue
		}
		place, ref := strings.TrimPrefix(text, "git+"), ""
		// The path starts at the first slash after the host, so an @ before
		// a user name is no part of it.
		host := len(start) - len("git+")
		if slash := strings.Index(place[host:], "/"); slash >= 0 {
			if at := strings.LastIndex(place, "@"); at > host+slash {
				place, ref = place[:at], place[at+1:]
			}
		}
		return Source{Type: SourceGit, Text: text, Place: place, Ref: ref}, nil
	}
	return Source{Type: SourceFile, Text: text}, nil
}
