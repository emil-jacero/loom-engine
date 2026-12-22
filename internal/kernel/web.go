package kernel

import (
	"context"
	"time"
)

// WebReader reads a web page. A field of zero means the limit of the spec.
type WebReader struct {
	Timeout  time.Duration
	MaxBytes int64
}

// Read returns the content of the page at the address and the media type that
// the server names.
func (r WebReader) Read(ctx context.Context, address string) (content []byte, mediaType string, err error) {
	panic("not implemented")
}
