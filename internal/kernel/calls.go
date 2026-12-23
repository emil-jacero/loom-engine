package kernel

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"time"
)

// Journal events of a model call (ADR 0021).
const (
	EventModelCallStart = "loom.model_call.start"
	EventModelCallEnd   = "loom.model_call.end"
)

// The status of a model call in its end entry.
const (
	CallOK      = "ok"      // the reply ended normally
	CallError   = "error"   // an error reply, or a model API that could not be reached
	CallRefused = "refused" // the reply called a tool that the step does not allow
	CallCut     = "cut"     // a streamed reply that ended before its message_stop event
)

// CallJournal is where the model proxy records the model calls of a step:
// one start entry before a call goes out, and one end entry when its reply
// has ended or the call has failed. *SQLite implements it.
type CallJournal interface {
	// CallStart writes the start entry and the request body in one
	// transaction. It returns ErrCallTaken when the run already has a call
	// of the same id, and writes nothing then.
	CallStart(ModelCallStart, []byte) error
	// CallEnd writes the end entry and the reply body (nil for no body) in
	// one transaction.
	CallEnd(ModelCallEnd, []byte) error
}

// ErrCallTaken means that the run already has a model call of that id.
var ErrCallTaken = errors.New("the run already has a model call of this id")

// ModelCallStart is what the start entry of a model call holds. The digest
// and the size of the request come from the body that CallStart stores.
type ModelCallStart struct {
	Run    string
	Step   string
	Call   string // unique in the run, such as c-3fa91c
	Model  string
	Stream bool
}

// ModelCallEnd is what the end entry of a model call holds. The digest and
// the size of the reply come from the body that CallEnd stores.
type ModelCallEnd struct {
	Run         string
	Step        string
	Call        string // the id of its start entry
	Model       string // the model of the request, as in its start entry
	Status      string // ok, error, refused or cut
	HTTPStatus  int    // 0 when the model API gave no reply
	RequestID   string // the request-id header of the reply
	StopReason  string
	DurationMS  int64
	Usage       json.RawMessage // as the model API gives it
	RefusedTool string          // the tool that was refused, with refused only
	Error       string          // a short text, with error and cut only
	Thinking    []Thinking
	Text        []string
	ToolCalls   []ToolCall

	FirstWordMS *int64     // from the sending of the call to the first word of its reply; nil when none arrived
	Since       CallSince  // the call it goes on from, and what changed since
	Prices      CallPrices // of the day of the call

	firstWord time.Time // when the first word arrived
	answered  string    // the model that the reply names
}

// Thinking is one thinking block of a reply. A redacted block is marked
// redacted and holds no text: its data is opaque, and none of it is kept.
type Thinking struct {
	Text     string `json:"text"`
	Redacted bool   `json:"redacted"`
}

// MarshalJSON writes a thinking block as {text} and a redacted one as
// {redacted: true}.
func (t Thinking) MarshalJSON() ([]byte, error) {
	if t.Redacted {
		return []byte(`{"redacted":true}`), nil
	}
	return json.Marshal(struct {
		Text string `json:"text"`
	}{t.Text})
}

// ToolCall is one call of a tool in a reply.
type ToolCall struct {
	ID    string          `json:"id"`
	Name  string          `json:"name"`
	Input json.RawMessage `json:"input"`
}

// BodyRef names a stored body: the SHA-256 digest of its raw bytes, in
// lowercase hex, and their count.
type BodyRef struct {
	Digest string `json:"digest"`
	Size   int64  `json:"size"`
}

var _ CallJournal = (*SQLite)(nil)

// CallStart writes the start entry of a model call and its request body.
func (s *SQLite) CallStart(c ModelCallStart, request []byte) error {
	return s.tx(func(tx *sql.Tx, now string) error {
		var taken int
		err := tx.QueryRow(`SELECT COUNT(*) FROM journal WHERE run_id = ? AND event = ? AND json_extract(attrs, '$.call') = ?`,
			c.Run, EventModelCallStart, c.Call).Scan(&taken)
		if err != nil {
			return err
		}
		if taken > 0 {
			return fmt.Errorf("model call %s of run %s: %w", c.Call, c.Run, ErrCallTaken)
		}
		ref, err := putBody(tx, request)
		if err != nil {
			return err
		}
		attrs := map[string]any{"call": c.Call, "model": c.Model, "stream": c.Stream, "request": ref}
		return record(tx, now, c.Run, EventModelCallStart, c.Step, attrs, map[string]any{})
	})
}

// CallEnd writes the end entry of a model call and its reply body.
func (s *SQLite) CallEnd(c ModelCallEnd, reply []byte) error {
	return s.tx(func(tx *sql.Tx, now string) error {
		attrs := map[string]any{
			"call":        c.Call,
			"model":       c.Model,
			"status":      c.Status,
			"http_status": c.HTTPStatus,
			"request_id":  c.RequestID,
			"stop_reason": c.StopReason,
			"duration_ms": c.DurationMS,
			// Empty for a call that starts a conversation.
			"goes_on_from": c.Since.Call,
			"changed":      c.Since.Changed,
			"prices":       c.Prices,
		}
		if c.FirstWordMS != nil {
			attrs["first_word_ms"] = *c.FirstWordMS
		}
		if len(c.Usage) > 0 {
			attrs["usage"] = c.Usage
		}
		if c.RefusedTool != "" {
			attrs["refused_tool"] = c.RefusedTool
		}
		if c.Error != "" {
			attrs["error"] = c.Error
		}
		if reply != nil {
			ref, err := putBody(tx, reply)
			if err != nil {
				return err
			}
			attrs["reply"] = ref
		}
		body := map[string]any{
			"thinking":   orEmpty(c.Thinking),
			"text":       orEmpty(c.Text),
			"tool_calls": orEmpty(c.ToolCalls),
		}
		return record(tx, now, c.Run, EventModelCallEnd, c.Step, attrs, body)
	})
}

// orEmpty gives an empty list for nil, so the entry holds [] and not null.
func orEmpty[T any](list []T) []T {
	if list == nil {
		return []T{}
	}
	return list
}

// putBody stores a body once, compressed, under the digest of its raw
// bytes, in the transaction of the entry that names it.
func putBody(tx *sql.Tx, raw []byte) (BodyRef, error) {
	sum := sha256.Sum256(raw)
	ref := BodyRef{Digest: hex.EncodeToString(sum[:]), Size: int64(len(raw))}
	var packed bytes.Buffer
	zw := gzip.NewWriter(&packed)
	if _, err := zw.Write(raw); err != nil {
		return BodyRef{}, err
	}
	if err := zw.Close(); err != nil {
		return BodyRef{}, err
	}
	_, err := tx.Exec(`INSERT OR IGNORE INTO bodies (digest, size, data) VALUES (?, ?, ?)`, ref.Digest, ref.Size, packed.Bytes())
	return ref, err
}

// Body returns the raw bytes of a stored body by its digest.
func (s *SQLite) Body(digest string) ([]byte, bool, error) {
	var packed []byte
	err := s.db.QueryRow(`SELECT data FROM bodies WHERE digest = ?`, digest).Scan(&packed)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	zr, err := gzip.NewReader(bytes.NewReader(packed))
	if err != nil {
		return nil, false, fmt.Errorf("body %s: %w", digest, err)
	}
	raw, err := io.ReadAll(zr)
	if err != nil {
		return nil, false, fmt.Errorf("body %s: %w", digest, err)
	}
	return raw, true, nil
}
