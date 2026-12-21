package kernel

// CallJournal is where the model proxy records the model calls of a step:
// one start entry before a call goes out, and one end entry when its reply
// has ended or the call has failed. *SQLite implements it.
type CallJournal interface {
	// CallStart writes the start entry and the request body in one
	// transaction.
	CallStart(ModelCallStart, []byte) error
	// CallEnd writes the end entry and the reply body (nil for no body) in
	// one transaction.
	CallEnd(ModelCallEnd, []byte) error
}

// ModelCallStart is what the start entry of a model call holds.
type ModelCallStart struct{}

// ModelCallEnd is what the end entry of a model call holds.
type ModelCallEnd struct{}

var _ CallJournal = (*SQLite)(nil)

// CallStart writes the start entry of a model call and its request body.
func (s *SQLite) CallStart(ModelCallStart, []byte) error { panic("not implemented") }

// CallEnd writes the end entry of a model call and its reply body.
func (s *SQLite) CallEnd(ModelCallEnd, []byte) error { panic("not implemented") }

// Body returns the raw bytes of a stored body by its digest.
func (s *SQLite) Body(digest string) ([]byte, bool, error) { panic("not implemented") }
