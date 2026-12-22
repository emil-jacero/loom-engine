package kernel

import (
	"context"
	"errors"
	"strings"

	"oras.land/oras-go/v2/registry"
)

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

// parseOCI reads the part of an OCI source after oci://. The place is the
// registry and the repository, and the name is a tag or a digest. No error
// holds a part of the text.
func parseOCI(rest string) (place, ref string, err error) {
	host, path, _ := strings.Cut(rest, "/")
	repository, ref, byDigest := strings.Cut(path, "@")
	if !byDigest {
		repository, ref, _ = strings.Cut(path, ":")
	}
	name := registry.Reference{Registry: host, Repository: repository, Reference: ref}
	switch {
	case name.ValidateRegistry() != nil:
		return "", "", errors.New("the OCI source names no registry: give oci://<registry>/<repository>:<tag>")
	case byDigest && strings.Contains(repository, ":"):
		return "", "", errors.New("the OCI source names a tag and a digest: give one of the two")
	case name.ValidateRepository() != nil:
		return "", "", errors.New("the OCI source names no repository that a registry can hold: give oci://<registry>/<repository>:<tag>")
	case ref == "":
		return "", "", errors.New("the OCI source names nothing to read: a tag or a digest is missing")
	case byDigest && name.ValidateReferenceAsDigest() != nil:
		return "", "", errors.New("the text after the @ of the OCI source is no digest, such as sha256: and 64 hex digits")
	case !byDigest && name.ValidateReferenceAsTag() != nil:
		return "", "", errors.New("the tag of the OCI source is no tag that a registry can hold")
	}
	return host + "/" + repository, ref, nil
}
