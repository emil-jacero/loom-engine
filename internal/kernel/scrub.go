package kernel

import (
	"bytes"
	"cmp"
	"encoding/base64"
	"encoding/json"
	"net/url"
	"slices"
)

// scrubber takes the credential of a connection out of what a service
// answers. Some services answer with the headers that they got, and the step
// and the journal must not see the credential there. Each byte of a secret
// text becomes an asterisk, so the length of a reply stays as it was.
type scrubber struct {
	secrets [][]byte // longest first
	held    []byte   // the last bytes of the stream so far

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
// as in a web address and as in a JSON text.
func newScrubber(texts ...string) *scrubber {
	s := &scrubber{}
	add := func(text string) {
		if len(text) >= minCredential && !slices.ContainsFunc(s.secrets, func(b []byte) bool { return string(b) == text }) {
			s.secrets = append(s.secrets, []byte(text))
		}
	}
	for _, text := range texts {
		add(text)
		add(base64.StdEncoding.EncodeToString([]byte(text)))
		add(url.QueryEscape(text))
		if quoted, err := json.Marshal(text); err == nil {
			add(string(quoted[1 : len(quoted)-1]))
		}
	}
	slices.SortStableFunc(s.secrets, func(a, b []byte) int { return cmp.Compare(len(b), len(a)) })
	return s
}

// mask replaces every secret text in b, in place.
func (s *scrubber) mask(b []byte) {
	for _, secret := range s.secrets {
		for at := 0; ; {
			i := bytes.Index(b[at:], secret)
			if i < 0 {
				break
			}
			for j := range secret {
				b[at+i+j] = '*'
			}
			at += i + len(secret)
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
// secret text. If it held back only an end that begins a secret text, the
// place where the reply is cut, or its delay, would tell the caller which text
// does, and a caller that chooses the text could work out the secret from it.
func (s *scrubber) next(p []byte) []byte {
	b := append(s.held, p...)
	s.hide(&s.at, b[len(s.held):])
	s.mask(b)
	keep := 0
	if len(s.secrets) > 0 {
		keep = min(len(s.secrets[0])-1, len(b))
	}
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
