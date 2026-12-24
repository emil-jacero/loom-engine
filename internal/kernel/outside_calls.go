package kernel

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
)

// Journal events of a call to the outside. The entry EventOutsideCall holds
// the whole call. The entry EventOutsideCallStart is written before a call
// goes out, so that a kernel that stops in the middle of an act leaves a
// trace of it. A call that is refused before it goes out has no start entry.
const (
	EventOutsideCallStart = "loom.outside_call.start"
	EventOutsideCall      = "loom.outside_call"
)

// The outcome of a call to the outside.
const (
	OutsidePassed  = "passed"  // the service answered, whatever its status
	OutsideRefused = "refused" // the gateway refused the call, and nothing went out
	OutsideFailed  = "failed"  // the credential could not be read, or the service gave no answer
	OutsideCut     = "cut"     // the reply broke off before its end
)

// OutsideCall is what the journal holds of a call to the outside. It never
// holds the credential of the connection.
type OutsideCall struct {
	Run  string `json:"-"` // empty for a caller that is no step
	Step string `json:"-"`

	Call       string  `json:"call"` // a random id, such as o-3fa91c22b071
	Actor      Actor   `json:"actor"`
	Connection string  `json:"connection,omitempty"`
	Connector  string  `json:"connector,omitempty"`
	Host       string  `json:"host,omitempty"` // of a read that is passed on by its host
	Acts       []Act   `json:"acts,omitempty"` // empty when the gateway could not tell
	Method     string  `json:"method"`
	Path       string  `json:"path,omitempty"`   // with its query, as the step sent it
	Grants     []Grant `json:"grants,omitempty"` // the lines of the workflow that allowed it

	Outcome     string        `json:"outcome,omitempty"`
	Reason      string        `json:"reason,omitempty"` // why it was refused, failed or cut
	HTTPStatus  int           `json:"http_status,omitempty"`
	ContentType string        `json:"content_type,omitempty"`
	Reply       *OutsideReply `json:"reply,omitempty"`
	Sent        int64         `json:"sent"`     // bytes of the body, or of a read that is passed on
	Received    int64         `json:"received"` // the same, on the way back
	DurationMS  int64         `json:"duration_ms"`
}

// String says in one line what became of the call, for a person.
func (c OutsideCall) String() string {
	what := c.Method + " " + c.Path
	if len(c.Acts) > 0 {
		acts := make([]string, len(c.Acts))
		for i, a := range c.Acts {
			acts[i] = a.String()
		}
		what = strings.Join(acts, ", ")
	}
	line := c.Outcome + ": " + what
	if c.Connection != "" {
		line += " at " + c.Connection
	}
	if c.Host != "" && c.Outcome == OutsidePassed {
		line += fmt.Sprintf(", %d bytes", c.Received)
	}
	if c.HTTPStatus != 0 {
		line += fmt.Sprintf(", HTTP %d", c.HTTPStatus)
	}
	if c.Reason != "" {
		line += ": " + c.Reason
	}
	return line
}

// ReadOutsideCall reads an entry of a call. That of its start has no outcome.
func ReadOutsideCall(e Entry) (OutsideCall, error) {
	c := OutsideCall{Run: e.RunID, Step: e.Step}
	if err := json.Unmarshal(e.Attrs, &c); err != nil {
		return OutsideCall{}, fmt.Errorf("journal %d: %w", e.Seq, err)
	}
	return c, nil
}

// OutsideReply names the body of a reply by its digest. It is the body that
// the caller got. A body past the limit of the gateway is not kept.
type OutsideReply struct {
	BodyRef
	Kept bool `json:"kept"`
}

// OutsideJournal is where the gateway records the calls to the outside.
// *SQLite implements it.
type OutsideJournal interface {
	// OutsideStart writes the entry of a call that is about to go out.
	OutsideStart(OutsideCall) error
	// OutsideEnd writes the entry of a call that has ended or was refused,
	// with the body of the reply, or nil for a body that is not kept.
	OutsideEnd(OutsideCall, []byte) error
}

var _ OutsideJournal = (*SQLite)(nil)

// OutsideStart writes the entry of a call that is about to go out.
func (s *SQLite) OutsideStart(c OutsideCall) error {
	return s.tx(func(tx *sql.Tx, now string) error {
		attrs := map[string]any{"call": c.Call, "actor": c.Actor, "method": c.Method, "grants": c.Grants, "acts": c.Acts}
		for name, value := range map[string]string{"connection": c.Connection, "connector": c.Connector, "host": c.Host, "path": c.Path} {
			if value != "" {
				attrs[name] = value
			}
		}
		return record(tx, now, c.Run, EventOutsideCallStart, c.Step, attrs, map[string]any{})
	})
}

// OutsideEnd writes the entry of a call that has ended or was refused, and
// the body of its reply in the same transaction.
func (s *SQLite) OutsideEnd(c OutsideCall, reply []byte) error {
	return s.tx(func(tx *sql.Tx, now string) error {
		if reply != nil {
			ref, err := putBody(tx, reply)
			if err != nil {
				return err
			}
			c.Reply = &OutsideReply{BodyRef: ref, Kept: true}
		}
		return record(tx, now, c.Run, EventOutsideCall, c.Step, c, map[string]any{})
	})
}

// OutsideCalls returns the entries of the calls of callers that are no step:
// the newest ones, at most so many, in the order of the journal. A call has
// the entry with which it ended. One with no end has that of its start, and no
// outcome: it is under way, or Loom stopped in the middle of it.
func (s *SQLite) OutsideCalls(most int) ([]Entry, error) {
	// A call has at most two entries, so twice as many hold enough calls.
	rows, err := s.db.Query(`SELECT seq, run_id, time, event, step, attrs, body FROM journal
		WHERE run_id = '' AND event IN (?, ?) ORDER BY seq DESC LIMIT ?`, EventOutsideCall, EventOutsideCallStart, 2*most)
	if err != nil {
		return nil, err
	}
	entries, err := scanEntries(rows)
	if err != nil {
		return nil, err
	}
	ended := map[string]bool{}
	var out []Entry
	for _, e := range entries {
		c, err := ReadOutsideCall(e)
		if err != nil {
			return nil, err
		}
		if e.Event == EventOutsideCall {
			ended[c.Call] = true
		} else if ended[c.Call] {
			continue
		}
		if len(out) < most {
			out = append(out, e)
		}
	}
	slices.Reverse(out)
	return out, nil
}

// newOutsideCallID returns a random id for a call.
func newOutsideCallID() string {
	b := make([]byte, 6)
	rand.Read(b) // never fails (crypto/rand)
	return "o-" + hex.EncodeToString(b)
}
