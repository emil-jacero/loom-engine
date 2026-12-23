package kernel

import (
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"
)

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

// maxSource is the most characters of a source outside Loom.
const maxSource = 1000

// outsideStarts are the starts of a source outside Loom.
var outsideStarts = []string{"git+https://", "git+http://", "git+ssh://", "git+file://", "https://", "http://", "oci://"}

// ParseSource reads what a person typed. A text that starts as a source
// outside Loom is refused when its address holds a password, when a web or an
// OCI address holds a user name, or when it has more than 1000 characters. A text
// that starts as a git source is one: its place is the address without git+
// and without the name, and its name is the text after the last @ of the
// path. A git source with no name, or with a name that starts with a hyphen,
// is refused. A text that starts with oci:// is an OCI artifact: its place is
// the registry and the repository, and its name is a tag or a digest, one of
// which it must have. A text that starts with https:// or http:// is a web
// page, with no place and no name. Every other text is a local file. It makes no call and reads no
// file. No error holds a part of the text.
func ParseSource(text string) (Source, error) {
	file := Source{Type: SourceFile, Text: text}
	start := ""
	for _, s := range outsideStarts {
		if strings.HasPrefix(text, s) {
			start = s
		}
	}
	if start == "" {
		return file, nil
	}
	if err := checkAuthority(start, text[len(start):]); err != nil {
		return Source{}, err
	}
	if utf8.RuneCountInString(text) > maxSource {
		return Source{}, fmt.Errorf("the source has more than %d characters, which is the limit", maxSource)
	}
	if start == "oci://" {
		place, ref, err := parseOCI(text[len(start):])
		if err != nil {
			return Source{}, err
		}
		return Source{Type: SourceOCI, Text: text, Place: place, Ref: ref}, nil
	}
	if !strings.HasPrefix(start, "git+") {
		return Source{Type: SourceWeb, Text: text}, nil
	}

	place, ref := strings.TrimPrefix(text, "git+"), ""
	// The path starts at the first slash after the host, so an @ before a
	// user name is no part of it.
	host := len(start) - len("git+")
	if slash := strings.Index(place[host:], "/"); slash >= 0 {
		if at := strings.LastIndex(place, "@"); at > host+slash {
			place, ref = place[:at], place[at+1:]
		}
	}
	switch {
	case ref == "":
		return Source{}, errors.New("the git source names nothing to read: a branch, a tag or a commit id is missing after the last @ of the path")
	case strings.HasPrefix(ref, "-"):
		return Source{}, errors.New("the name in the git source starts with a hyphen, which git would read as an option")
	}
	return Source{Type: SourceGit, Text: text, Place: place, Ref: ref}, nil
}

// checkAuthority checks the part of an address between its :// and its path:
// the login, if there is one, the host and the port. rest is what follows the
// start of the source.
func checkAuthority(start, rest string) error {
	if end := strings.IndexAny(rest, "/?#"); end >= 0 {
		rest = rest[:end]
	}
	host := rest
	if at := strings.LastIndex(rest, "@"); at >= 0 {
		user := rest[:at]
		host = rest[at+1:]
		// A user name in a web address is often an access token.
		if start == "oci://" {
			return errors.New("a source holds no login: give the registry with no user name and no password")
		}
		if start != "git+ssh://" && start != "git+file://" {
			return errors.New("a source holds no login: give the web address with no user name and no password")
		}
		if strings.Contains(user, ":") || strings.Contains(strings.ToLower(user), "%3a") {
			return errors.New("a source holds no login: give the address with no password")
		}
	}
	// A port that is no number can be the start of a password that holds a
	// slash, so it is refused here, before any message repeats the text.
	if _, after, ok := strings.Cut(host, "]"); ok && strings.HasPrefix(host, "[") {
		host = after
	}
	if _, port, ok := strings.Cut(host, ":"); ok && strings.Trim(port, "0123456789") != "" {
		return errors.New("the address of the source has a port that is no number")
	}
	return nil
}
