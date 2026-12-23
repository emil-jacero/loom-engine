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
