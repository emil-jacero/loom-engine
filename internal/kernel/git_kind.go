package kernel

import "context"

// GitKind is the storage kind git.
type GitKind struct{}

var _ StorageKind = GitKind{}

// Resolve turns the name in a git source into the id of a commit.
func (GitKind) Resolve(ctx context.Context, src Source) (Pointer, error) {
	panic("not implemented")
}

// Read returns the commit object with this id.
func (GitKind) Read(ctx context.Context, place, contentID string) ([]byte, error) {
	panic("not implemented")
}
