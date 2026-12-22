package kernel

import (
	"context"
	"regexp"
	"strings"
	"time"
	"unicode"
)

// Limits of one read of a record from outside.
const (
	ReadTimeout = 60 * time.Second
	MaxRecord   = 4 << 20
)

// Pointer names one content at a place outside Loom.
type Pointer struct {
	Place     string
	ContentID string
	MediaType string
}

// StorageKind reads the record of a pointer from its place.
type StorageKind interface {
	// Resolve turns the name in a source into a pointer. It has read and
	// checked the record when it returns.
	Resolve(ctx context.Context, src Source) (Pointer, error)
	// Read returns the record, checked against the content id.
	Read(ctx context.Context, place, contentID string) ([]byte, error)
}

// terminalCode is a code that a terminal acts on: ESC and [, or U+009B, then
// its parameters and its last letter.
var terminalCode = regexp.MustCompile("(\x1b\\[|\u009b)[0-?]*[ -/]*[\\x40-~]")

// withoutControls takes each terminal code, each other control character and
// each character that changes the direction of the text out of a text of a
// server, so that no message and no fact repeats one. A tab stands between
// words, so a space takes its place.
func withoutControls(text string) string {
	return strings.Map(func(r rune) rune {
		switch {
		case r == '\t':
			return ' '
		case unicode.IsControl(r) || unicode.Is(unicode.Bidi_Control, r):
			return -1
		}
		return r
	}, terminalCode.ReplaceAllString(text, ""))
}
