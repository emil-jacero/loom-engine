package kernel

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
)

// Artifacts is a directory of files named by their SHA-256 digest. A file is
// written once and never changed (principle 9).
type Artifacts struct {
	Dir string
	// MaxFile is how many bytes a file may have that a step hands over, or
	// that a run starts on.
	// 0 means DefaultMaxFile.
	MaxFile int64
}

// DefaultMaxFile is the limit when none is set. ADR 0040 has the measurement
// that it rests on.
const DefaultMaxFile = 100_000_000

func (a Artifacts) limit() int64 {
	if a.MaxFile > 0 {
		return a.MaxFile
	}
	return DefaultMaxFile
}

// ArtifactRef points from a journal record to a stored artifact, or hands
// CreateRun a stored artifact that a run takes in (Run.TookIn). Revision
// and Why name the revision that the artifact added. A record of a step
// that ended before artifacts had revisions holds neither. Memory names
// the memory that the artifact was written through: Revision is then a
// revision of the project artifact that the run bound to that memory.
type ArtifactRef struct {
	Name      string `json:"name"`
	MediaType string `json:"media_type"`
	Digest    string `json:"digest"`
	Revision  int    `json:"revision,omitempty"`
	Why       string `json:"why,omitempty"`
	Memory    string `json:"memory,omitempty"`
	// Facts holds the facts that the step set on the artifact. The key is
	// left out when the step set none.
	Facts map[string]string `json:"facts,omitempty"`
	// Data says that the artifact is a member of the output of the step, and
	// no file that the step returned.
	Data bool `json:"data,omitempty"`
	// Kind is the kind that the gives of the step declare, and Fields the
	// values of its fields, which the store keeps beside the revision.
	Kind   string       `json:"kind,omitempty"`
	Fields []FieldValue `json:"-"`
	// Run is the run whose artifact this is, when it is not the one of the
	// entry: a run that goes on from an earlier one has its own changed thing in
	// place of what the step of the earlier run gave.
	Run string `json:"run,omitempty"`
}

// Put stores content under its digest and returns the digest. Storing the
// same content again changes nothing.
func (a Artifacts) Put(content []byte) (string, error) {
	sum := sha256.Sum256(content)
	digest := hex.EncodeToString(sum[:])
	if _, err := os.Stat(a.Path(digest)); err == nil {
		return digest, nil
	} else if !errors.Is(err, fs.ErrNotExist) {
		return "", err
	}
	return a.put(func(w io.Writer) error {
		_, err := w.Write(content)
		return err
	})
}

// put stores what write writes under its digest and returns the digest.
func (a Artifacts) put(write func(io.Writer) error) (string, error) {
	if err := os.MkdirAll(a.Dir, 0o755); err != nil {
		return "", err
	}
	tmp, err := os.CreateTemp(a.Dir, ".put-*")
	if err != nil {
		return "", err
	}
	defer os.Remove(tmp.Name()) // a no-op once the file has its final name
	h := sha256.New()
	if err := write(io.MultiWriter(tmp, h)); err != nil {
		tmp.Close()
		return "", err
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return "", err
	}
	if err := tmp.Close(); err != nil {
		return "", err
	}
	if err := os.Chmod(tmp.Name(), 0o444); err != nil {
		return "", err
	}
	digest := hex.EncodeToString(h.Sum(nil))
	// Link fails if the name exists, so a file is never overwritten.
	if err := os.Link(tmp.Name(), a.Path(digest)); err != nil && !errors.Is(err, fs.ErrExist) {
		return "", err
	}
	return digest, nil
}

// PutAll stores a step's artifacts and returns what the end record holds.
// The store numbers each revision when it writes the end record.
func (a Artifacts) PutAll(arts []Artifact) ([]ArtifactRef, error) {
	refs := make([]ArtifactRef, 0, len(arts))
	for _, art := range arts {
		var digest string
		var err error
		if art.path != "" {
			digest, err = a.putFile(art.path)
		} else {
			digest, err = a.Put([]byte(art.Content))
		}
		if err != nil {
			return nil, err
		}
		refs = append(refs, ArtifactRef{Name: art.Name, MediaType: art.MediaType, Digest: digest, Why: art.Why, Memory: art.Memory, Facts: art.Facts, Data: art.Data, Kind: art.Kind, Fields: art.Fields})
	}
	return refs, nil
}

// Path returns where the artifact with this digest is stored.
func (a Artifacts) Path(digest string) string {
	return filepath.Join(a.Dir, digest)
}
