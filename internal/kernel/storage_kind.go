package kernel

import (
	"context"
	"time"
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
