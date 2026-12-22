package kernel

import "context"

// OCIKind is the storage kind oci.
type OCIKind struct{}

var _ StorageKind = OCIKind{}

// Resolve turns the tag or the digest in an OCI source into the digest of a
// manifest.
func (OCIKind) Resolve(ctx context.Context, src Source) (Pointer, error) {
	panic("not implemented")
}

// Read returns the manifest with this digest.
func (OCIKind) Read(ctx context.Context, place, contentID string) ([]byte, error) {
	panic("not implemented")
}
