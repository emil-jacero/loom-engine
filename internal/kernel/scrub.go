package kernel

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"slices"
	"strings"
)

// scrubber takes the credential of a connection out of what a service
// answers. Some services answer with the headers that they got, and the step
// and the journal must not see the credential there. Each byte of a secret
// text becomes an asterisk, so the length of a reply stays as it was.
type scrubber struct {
	secrets []string
	starts  [256]bool // the bytes that a secret text can begin with
	keep    int       // one fewer than the longest secret text, in its longest spelling
	held    []byte    // the last bytes of the stream so far

	marks []string // what a service writes in front of a key of its own
	at    markReader
}

// A service can hand out keys of its own, which nobody knows before. A mark
// that ends in a quote is the name of a field of a JSON text, and the key is
// the string after it. A mark that ends in = is a part of a web address, and
// the key is what follows.
type markReader struct {
	last  []byte // the last bytes, as many as the longest mark
	state markState
}

type markState int

const (
	noMark     markState = iota
	afterField           // between the name of a field and its value
	inField              // in the string of the field
	inAddress            // in the part of a web address
)

// hide replaces the keys that follow a mark in b, in place. r goes along a
// stream, so a mark may be cut in two.
func (s *scrubber) hide(r *markReader, b []byte) {
	for i, c := range b {
		switch r.state {
		case afterField:
			if c == '"' {
				r.state = inField
			} else if c != ':' && c != ' ' && c != '\t' && c != '\r' && c != '\n' {
				r.state = noMark
			}
		case inField:
			if c == '"' {
				r.state = noMark
			} else {
				b[i] = '*'
			}
			continue
		case inAddress:
			if c > ' ' && c != '"' && c != '\'' && c != '&' && c != '#' && c != '\\' && c != '<' && c != '>' && c != ')' {
				b[i] = '*'
				continue
			}
			r.state = noMark
		}
		r.last = append(r.last, c)
		if len(r.last) > 64 {
			r.last = slices.Clone(r.last[32:])
		}
		if c != '"' && c != '=' || r.state != noMark {
			continue
		}
		for _, mark := range s.marks {
			if bytes.HasSuffix(r.last, []byte(mark)) {
				r.state = inAddress
				if c == '"' {
					r.state = afterField
				}
			}
		}
	}
}

// newScrubber looks for the given texts, and for each of them also in base64,
// with the alphabet for a URL too, and with no padding. It finds each of these
// in every spelling of its characters (spellings).
func newScrubber(texts ...string) *scrubber {
	s := &scrubber{}
	add := func(text string) {
		if len(text) < minCredential || slices.Contains(s.secrets, text) {
			return
		}
		s.secrets = append(s.secrets, text)
		longest := 0
		for i := range len(text) {
			most := 0
			for _, as := range spellings[text[i]] {
				most = max(most, len(as))
				if i == 0 {
					s.starts[as[0]] = true
				}
			}
			longest += most
		}
		s.keep = max(s.keep, longest-1)
	}
	for _, text := range texts {
		add(text)
		add(strings.TrimRight(text, "=")) // a login is in base64 already
		for _, as := range []*base64.Encoding{base64.StdEncoding, base64.RawStdEncoding, base64.URLEncoding, base64.RawURLEncoding} {
			add(as.EncodeToString([]byte(text)))
		}
	}
	return s
}

// spellings are the ways in which a reply can hold a character: as it is, as
// in a URL, as in a JSON text and as in HTML. No usual encoder touches a
// letter, a digit or one of - . _ ~, so those stand only as they are. A key
// is mostly made of them, so little of a reply is held back.
var spellings = func() (table [256][]string) {
	names := map[byte]string{'&': "&amp;", '<': "&lt;", '>': "&gt;", '"': "&quot;", '\'': "&apos;"}
	for i := range table {
		c := byte(i)
		plain := string([]byte{c})
		table[c] = []string{plain}
		if 'a' <= c && c <= 'z' || 'A' <= c && c <= 'Z' || '0' <= c && c <= '9' || strings.IndexByte("-._~", c) >= 0 {
			continue
		}
		for _, form := range []string{"%%%02x", `\u%04x`, "&#x%x;", "&#%d;", "&#%03d;"} {
			table[c] = append(table[c], fmt.Sprintf(form, c))
		}
		if strings.IndexByte(`/"'\`, c) >= 0 {
			table[c] = append(table[c], `\`+plain)
		}
		if c == ' ' {
			table[c] = append(table[c], "+")
		}
		if name, ok := names[c]; ok {
			table[c] = append(table[c], name)
		}
	}
	return table
}()

// spelled returns how many bytes at the start of b are the text, each
// character in one of its spellings, or -1 when b does not begin with it.
// The digits of an escape may be in capitals.
func spelled(b []byte, text string) int {
	if text == "" {
		return 0
	}
	for i, as := range spellings[text[0]] {
		if len(b) < len(as) || string(b[:len(as)]) != as && (i == 0 || !strings.EqualFold(string(b[:len(as)]), as)) {
			continue
		}
		if rest := spelled(b[len(as):], text[1:]); rest >= 0 {
			return len(as) + rest
		}
	}
	return -1
}

// mask replaces every secret text in b, in place.
func (s *scrubber) mask(b []byte) {
	var found [][]byte
	for i, c := range b {
		if !s.starts[c] {
			continue
		}
		for _, secret := range s.secrets {
			if n := spelled(b[i:], secret); n > 0 {
				found = append(found, b[i:i+n])
			}
		}
	}
	for _, part := range found {
		for i := range part {
			part[i] = '*'
		}
	}
}

func (s *scrubber) text(v string) string {
	b := []byte(v)
	s.hide(&markReader{}, b)
	s.mask(b)
	return string(b)
}

// next takes the next bytes of a stream and returns what can be passed on.
// It always holds back the same number of bytes, one fewer than the longest
// secret text can have. If it held back only an end that begins a secret text, the
// place where the reply is cut, or its delay, would tell the caller which text
// does, and a caller that chooses the text could work out the secret from it.
func (s *scrubber) next(p []byte) []byte {
	b := append(s.held, p...)
	s.hide(&s.at, b[len(s.held):])
	s.mask(b)
	keep := min(s.keep, len(b))
	out := b[:len(b)-keep]
	s.held = slices.Clone(b[len(b)-keep:])
	return out
}

// rest returns what was held back, at the end of the stream.
func (s *scrubber) rest() []byte {
	b := s.held
	s.held = nil
	return b
}
