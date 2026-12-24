package kernel

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"unicode/utf8"
)

// A thing that is no text travels as a file, and never inside the JSON of a
// step. What a step takes lies in a folder that its function gets as the
// argument files, and what it gives lies in the folder that its function
// returns. The declared media type says which way a thing goes, so that a
// module knows it before anything runs (ADR 0040).

const (
	// filesArgument is the argument of a step function that takes the folder
	// with the files that the step takes.
	filesArgument = "files"
	// envelopeFile is the envelope in the folder that a step returns.
	envelopeFile = "envelope.json"
)

// textTypes are the media types of a text whose name does not say so.
var textTypes = []string{
	"application/javascript", "application/json", "application/jsonl", "application/graphql", "application/sql",
	"application/toml", "application/x-ndjson", "application/x-sh", "application/x-yaml", "application/xml", "application/yaml",
}

// travelsAsFile reports whether a thing that is declared with this media type
// is a file and no text. */* is a text, as it was before there were files. Any
// other pattern but text/* is a file.
func travelsAsFile(mediaType string) bool {
	base, _, _ := strings.Cut(mediaType, ";")
	base = strings.ToLower(strings.TrimSpace(base))
	if base == "" || base == "*/*" || strings.HasPrefix(base, "text/") || slices.Contains(textTypes, base) {
		return false
	}
	for _, ending := range []string{"+json", "+xml", "+yaml"} {
		if strings.HasSuffix(base, ending) {
			return false
		}
	}
	return true
}

// TravelsAsFile reports whether what the memory holds reaches a step as a
// file. A memory with no media type takes text only.
func (m MemoryDecl) TravelsAsFile() bool {
	return m.MediaType == "*/*" || travelsAsFile(m.MediaType)
}

// takesWhat names what the memory takes, for an error.
func (m MemoryDecl) takesWhat() string {
	if m.MediaType == "" {
		return "text"
	}
	return m.MediaType
}

// reads reports whether m takes everything that the memory other may hold, and
// in the same way.
func (m MemoryDecl) reads(other MemoryDecl) bool {
	switch {
	case m.MediaType == other.MediaType:
		return true
	case m.MediaType == "":
		return !other.TravelsAsFile()
	case other.MediaType == "":
		return false
	}
	return Give{MediaType: m.MediaType}.allows(other.MediaType)
}

// returnsFolder reports whether the function of the step returns a folder, and
// not a text: one of its gives is a file.
func (s Step) returnsFolder() bool {
	return s.launched() && slices.ContainsFunc(s.Gives, func(g Give) bool { return travelsAsFile(g.MediaType) })
}

// takesFile reports whether the take names a thing that is a file.
func (t Topology) takesFile(take Take) bool {
	if take.Memory != "" {
		return t.Memory[take.Memory].TravelsAsFile()
	}
	giver, _ := t.Step(take.Step)
	g, ok := giver.give(take.Name)
	return ok && travelsAsFile(g.MediaType)
}

// takesFiles reports whether the function of the step gets the argument files.
func (t Topology) takesFiles(s Step) bool {
	return s.launched() && slices.ContainsFunc(s.Takes, t.takesFile)
}

// checkFiles refuses what cannot travel as a file: a name that is no place in
// a folder, two names of which one would be a folder and a file, an argument
// that is given twice, and a file as the text of an inner run.
func checkFiles(t Topology) error {
	for _, s := range t.Steps {
		for _, g := range s.Gives {
			if !travelsAsFile(g.MediaType) {
				continue
			}
			name := strings.TrimSuffix(g.Name, "/*")
			if err := checkFilePath(s.ID); err != nil {
				return fmt.Errorf("manifest: step %q gives the file %q, and the id of the step %w", s.ID, g.Name, err)
			}
			if err := checkFilePath(name); err != nil {
				return fmt.Errorf("manifest: step %q gives the file %q, whose name %w", s.ID, g.Name, err)
			}
			if g.Name == envelopeFile {
				return fmt.Errorf("manifest: step %q gives the file %q, which is the name of the envelope in the folder that the step returns", s.ID, g.Name)
			}
			for _, other := range s.Gives {
				if travelsAsFile(other.MediaType) && strings.HasPrefix(other.Name, g.Name+"/") {
					return fmt.Errorf("manifest: step %q gives the files %q and %q, and the first would be the folder of the other", s.ID, g.Name, other.Name)
				}
			}
		}
		if s.Kind == KindWorkflow {
			for _, take := range s.sources() {
				if t.takesFile(take) {
					return fmt.Errorf("manifest: step %q takes %s as the text of an inner run, and it is a file and no text", s.ID, take)
				}
			}
			continue
		}
		if !t.takesFiles(s) {
			continue
		}
		if _, secret := s.Secrets[filesArgument]; secret || s.Snapshot == filesArgument {
			return fmt.Errorf("manifest: step %q takes a file, so the argument %s of its function takes the folder with the files; give the secret or the snapshot another name", s.ID, filesArgument)
		}
	}
	return nil
}

// checkFilePath refuses a name that is no plain place inside a folder.
func checkFilePath(name string) error {
	if name == "." || path.Clean(name) != name || !filepath.IsLocal(filepath.FromSlash(name)) || strings.ContainsAny(name, "\\\x00") {
		return errors.New("is no place in a folder: it has no .. in it, no empty part and no slash at its start or end")
	}
	return nil
}

// FileTooLarge says that a file is over the limit of the store.
type FileTooLarge struct {
	Name  string
	Size  int64
	Limit int64
}

func (e *FileTooLarge) Error() string {
	size, limit := megabytes(e.Size), megabytes(e.Limit)
	if size == limit { // it is over the limit by less than what is shown
		size = fmt.Sprintf("%d bytes", e.Size)
	}
	return fmt.Sprintf("the file %q has %s, and a file may have at most %s (LOOM_MAX_FILE_MB changes that)", e.Name, size, limit)
}

func megabytes(n int64) string {
	if n < 1_000_000 {
		return fmt.Sprintf("%d bytes", n)
	}
	return fmt.Sprintf("%.1f MB", float64(n)/1e6)
}

// readFolder completes the artifacts of an envelope that came in the folder
// dir: one with no content lies in the folder under its name. A file stays
// there, and the artifact gets its path. A text is read. An error means that
// the launch failed. It names the artifact and holds nothing of its content.
func readFolder(dir string, s Step, arts []Artifact, limit int64) error {
	for i, a := range arts {
		g, ok := s.give(a.Name)
		if !ok {
			continue // Handed refuses it, and says what the step gives
		}
		file := travelsAsFile(g.MediaType)
		if !a.noContent {
			if file {
				return fmt.Errorf("envelope: the step %q handed over the content of %q inside its envelope, and a thing with the media type %s travels as a file: put it into the folder and leave out content", s.ID, a.Name, g.MediaType)
			}
			continue
		}
		if err := checkFilePath(a.Name); err != nil {
			return fmt.Errorf("envelope: the step %q handed over the file %q, whose name %w", s.ID, a.Name, err)
		}
		content, err := inFolder(dir, a.Name, limit, !file)
		if err != nil {
			return fmt.Errorf("envelope: the step %q handed over %q: %w", s.ID, a.Name, err)
		}
		if file {
			arts[i].path = filepath.Join(dir, filepath.FromSlash(a.Name))
			continue
		}
		if !utf8.Valid(content) {
			return fmt.Errorf("envelope: the step %q handed over %q, which is no text in UTF-8, and its gives declare %q: declare the media type of a file, such as image/png", s.ID, a.Name, g.MediaType)
		}
		arts[i].Content = string(content)
	}
	return nil
}

// inFolder looks for a file in a folder that a step returned, and reads it
// when read says so. The step chose what the folder holds, so a link in it
// is refused: the kernel would read for the step what the link leads to.
func inFolder(dir, name string, limit int64, read bool) ([]byte, error) {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, err
	}
	defer root.Close()
	parts := strings.Split(name, "/")
	for i := range parts {
		info, err := root.Lstat(path.Join(parts[:i+1]...))
		if err != nil || (i < len(parts)-1 && !info.IsDir()) {
			return nil, errors.New("the folder that the step returned has no such file")
		}
		if i < len(parts)-1 {
			continue
		}
		if !info.Mode().IsRegular() {
			return nil, errors.New("it is a link or a folder in the folder that the step returned, and no file")
		}
		if info.Size() > limit {
			return nil, &FileTooLarge{Name: name, Size: info.Size(), Limit: limit}
		}
	}
	if read {
		return root.ReadFile(name)
	}
	// The file is opened here, so that one with a mode that keeps the kernel
	// out is a fault of the step, and does not stop the loop when it is stored.
	f, err := root.Open(name)
	if err != nil {
		return nil, err
	}
	return nil, f.Close()
}

// filesFolder writes the folder with the files that a step takes, from its
// bundle, which names the digest and the place of each. The path is empty for
// a step that takes no file. The files are copies, because a step module runs
// in a container, which gets the folder and not what a link points at. The
// limit is not looked at again: it held when the file came in, and a run that
// waited for a person must not end because the limit is another one today.
func (k *Kernel) filesFolder(t Topology, step Step, raw []byte) (string, func(), error) {
	if !t.takesFiles(step) {
		return "", func() {}, nil
	}
	var b bundle
	if err := json.Unmarshal(raw, &b); err != nil {
		return "", nil, fmt.Errorf("bundle: %w", err)
	}
	digests := map[string]string{} // by place
	for _, things := range b.Files {
		for _, f := range things {
			digests[f.Path] = f.Digest
		}
	}
	for _, m := range b.Memory {
		digests[m.Path] = m.Digest
	}
	delete(digests, "") // what stands in the bundle as text
	dir, err := os.MkdirTemp("", "loom-files-*")
	if err != nil {
		return "", nil, err
	}
	remove := func() { os.RemoveAll(dir) }
	for _, place := range slices.Sorted(maps.Keys(digests)) {
		to := filepath.Join(dir, filepath.FromSlash(place))
		if err = os.MkdirAll(filepath.Dir(to), 0o700); err == nil {
			err = copyFile(k.Artifacts.Path(digests[place]), to)
		}
		if err != nil {
			remove()
			return "", nil, err
		}
	}
	return dir, remove, nil
}

// returnFolder makes the empty folder that takes what the step returns. The
// path is empty for a step that returns a text.
func returnFolder(step Step) (string, func(), error) {
	if !step.returnsFolder() {
		return "", func() {}, nil
	}
	dir, err := os.MkdirTemp("", "loom-return-*")
	if err != nil {
		return "", nil, err
	}
	return dir, func() { os.RemoveAll(dir) }, nil
}

// readEnvelopeFile returns the envelope in the folder that a step returned.
func readEnvelopeFile(dir string) ([]byte, error) {
	out, err := inFolder(dir, envelopeFile, maxEnvelope, true)
	var large *FileTooLarge
	if errors.As(err, &large) {
		return nil, fmt.Errorf("%s has %s, and an envelope may have at most %s: put a long text into a file beside it", envelopeFile, megabytes(large.Size), megabytes(large.Limit))
	}
	if err != nil {
		return nil, fmt.Errorf("the step gives a file, so its function returns a folder with %s: %w", envelopeFile, err)
	}
	return out, nil
}

// maxEnvelope is the largest envelope in a folder. It holds text only.
const maxEnvelope = 64 << 20

// putFile stores the file at from under its digest and returns the digest. It
// reads the file in parts, so a large one takes no memory.
func (a Artifacts) putFile(from string) (string, error) {
	src, err := os.Open(from)
	if err != nil {
		return "", err
	}
	defer src.Close()
	return a.put(func(w io.Writer) error {
		_, err := io.Copy(w, src)
		return err
	})
}
