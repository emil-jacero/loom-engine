package main

import (
	"bytes"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"text/tabwriter"
	"unicode/utf8"

	"github.com/emil-jacero/loom-engine/internal/kernel"
)

const artifactUsage = `usage:
  loom artifact add <name> <source> -m "<why>" [--fact <name>=<value>]... [--media-type <type>]
  loom artifact facts <name|address>[@<revision>]
  loom artifact edit <name> -m "<why>"
  loom artifact show <name|address>[@<revision>]
  loom artifact list [<name|address>]
  loom artifact list --run <run>
a <source> is a file, a web page (http:// or https://) of which Loom keeps a
copy, a git commit (git+<address>@<name>) or an OCI artifact
(oci://<registry>/<repository>:<tag>, or @<digest> in place of :<tag>)`

// artifact runs the commands on the revisions of an artifact. add and edit
// take a project artifact only. facts prints the facts of the newest
// revision of a project artifact, or of the revision after the @. show,
// facts and list take a name or an address, loom:<name>, and show and list
// take a project artifact or a run's own artifact, <run>/<name>. list with no name prints the project
// artifacts. list --run <run> prints what the run took in and what it wrote.
func artifact(ctx context.Context, store *kernel.SQLite, artifacts kernel.Artifacts, args []string, out io.Writer) error {
	if len(args) >= 1 && args[0] == "edit" {
		return editArtifact(store, artifacts, args[1:], out)
	}
	if len(args) >= 1 && args[0] == "add" {
		return addArtifact(ctx, store, artifacts, args[1:], out)
	}
	if len(args) >= 1 && args[0] == "list" && slices.Contains(args[1:], "--run") {
		return listRunArtifacts(store, args[1:], out)
	}
	if len(args) == 1 && args[0] == "list" {
		return listProjectArtifacts(store, out)
	}
	if len(args) != 2 {
		return errors.New(artifactUsage)
	}
	switch args[0] {
	case "show":
		return showRevision(ctx, store, artifacts, args[1], out)
	case "facts":
		return showFacts(store, args[1], out)
	case "list":
		return listRevisions(store, args[1], out)
	default:
		return fmt.Errorf("unknown artifact command %q\n%s", args[0], artifactUsage)
	}
}

// showFacts runs loom artifact facts. It prints the address, the revision
// and then each fact of the revision, sorted by name, so the facts of the
// kernel, which start with loom., come first. After them come the values of
// the declared fields of its kind, each on a line that starts with field. The
// revision is the one after the last @, or the newest one.
func showFacts(store *kernel.SQLite, arg string, out io.Writer) error {
	name, rev, err := pickRevision(store, arg)
	if err != nil {
		return err
	}
	w := tabwriter.NewWriter(out, 0, 4, 2, ' ', 0)
	fmt.Fprintf(w, "address\t%s\n", kernel.Address(name))
	fmt.Fprintf(w, "revision\t%d\n", rev.Number)
	all := rev.AllFacts()
	for _, fact := range slices.Sorted(maps.Keys(all)) {
		fmt.Fprintf(w, "%s\t%s\n", fact, all[fact])
	}
	// The name of a fact holds no space, so a field is never taken for one.
	values, err := store.FieldValues(name, rev.Number)
	if err != nil {
		return err
	}
	for _, v := range values {
		fmt.Fprintf(w, "field %s\t%s\n", v.Name, v.Value)
	}
	return w.Flush()
}

// pickRevision reads <name>[@<number>] or an address, through
// kernel.ParseArtifactRef: the revision after the last @, or the newest
// one. An @ that is not followed by digits only is part of the name. It
// fails for a refused address, for an artifact with no revision and for a
// number that is no revision.
func pickRevision(store *kernel.SQLite, arg string) (string, kernel.Revision, error) {
	name, number, err := kernel.ParseArtifactRef(arg)
	var zero *kernel.RevisionZeroError
	if errors.As(err, &zero) {
		// There is no revision 0: say what the newest is, as before.
		revs, rerr := revisionsOf(store, zero.Name)
		if rerr != nil {
			return "", kernel.Revision{}, rerr
		}
		return "", kernel.Revision{}, fmt.Errorf("artifact %s: no revision 0 (the newest is %d)", zero.Name, len(revs))
	}
	if err != nil {
		return "", kernel.Revision{}, err
	}
	revs, err := revisionsOf(store, name)
	if err != nil {
		return "", kernel.Revision{}, err
	}
	if number > len(revs) {
		return "", kernel.Revision{}, fmt.Errorf("artifact %s: no revision %d (the newest is %d)", name, number, len(revs))
	}
	if number > 0 {
		return name, revs[number-1], nil
	}
	return name, revs[len(revs)-1], nil
}

// showRevision prints the content of one revision and nothing else: the
// revision after the last @, or the newest one. An @ that is not followed by
// digits only is part of the name. For a pointer the content is the record
// that its place holds, the commit object or the manifest, which is read at
// each call.
func showRevision(ctx context.Context, store *kernel.SQLite, artifacts kernel.Artifacts, arg string, out io.Writer) error {
	name, rev, err := pickRevision(store, arg)
	if err != nil {
		return err
	}
	var content []byte
	if rev.IsPointer() {
		content, err = storageKinds[rev.StorageKind].Read(ctx, rev.Place, rev.Digest)
	} else {
		content, err = os.ReadFile(artifacts.Path(rev.Digest))
	}
	if err != nil {
		return fmt.Errorf("artifact %s@%d: %w", name, rev.Number, err)
	}
	_, err = out.Write(content)
	return err
}

// listRevisions prints each revision of an artifact, oldest first. The
// argument is a name, taken as it is, or an address, read through
// kernel.ParseArtifactRef. An address takes no revision: list prints them all.
func listRevisions(store *kernel.SQLite, arg string, out io.Writer) error {
	name := arg
	if strings.HasPrefix(arg, "loom:") {
		var number int
		var err error
		name, number, err = kernel.ParseArtifactRef(arg)
		var zero *kernel.RevisionZeroError
		if number != 0 || errors.As(err, &zero) {
			return fmt.Errorf("artifact list %s: list takes no revision, it prints them all", arg)
		}
		if err != nil {
			return err
		}
	}
	revs, err := revisionsOf(store, name)
	if err != nil {
		return err
	}
	w := tabwriter.NewWriter(out, 0, 4, 2, ' ', 0)
	fmt.Fprintln(w, "REVISION\tTIME\tMAKER\tDIGEST\tWHY")
	for _, v := range revs {
		// A why is printed on one line, so that each revision is one line.
		why := strings.Join(strings.Fields(v.Why), " ")
		fmt.Fprintf(w, "%d\t%s\t%s\t%s\t%s\n", v.Number, v.Time, v.MakerName(), v.Digest, why)
	}
	return w.Flush()
}

// revisionsOf returns the revisions of an artifact, and fails for an
// artifact with none.
func revisionsOf(store *kernel.SQLite, name string) ([]kernel.Revision, error) {
	revs, err := store.Revisions(name)
	if err != nil {
		return nil, err
	}
	if len(revs) == 0 {
		return nil, fmt.Errorf("artifact %s: no revision", name)
	}
	return revs, nil
}

func isDigits(s string) bool {
	return s != "" && strings.Trim(s, "0123456789") == ""
}

// editMediaType is the media type of a revision that a person saves. Its
// content is text in UTF-8 (assumption A13 of add-project-artifacts).
const editMediaType = "text/plain; charset=utf-8"

// editArtifact runs loom artifact edit <name> -m <why>. It writes the newest
// revision that counts of a project artifact to a temporary file, or an
// empty file for a name with no revision that counts, starts the editor that EDITOR names with the file
// as the last argument, and waits. A newest revision that is a pointer or is
// not text in UTF-8 is refused before the editor starts. Saved content that is not empty and that
// differs is the next revision, made by a person, with the why. The why, the
// name and EDITOR are checked before the editor starts.
func editArtifact(store *kernel.SQLite, artifacts kernel.Artifacts, args []string, out io.Writer) error {
	fs := flag.NewFlagSet("artifact edit", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	why := fs.String("m", "", "")
	pos, err := parseInterspersed(fs, args)
	if err != nil {
		return fmt.Errorf("artifact edit: %w\n%s", err, artifactUsage)
	}
	if len(pos) != 1 {
		return fmt.Errorf("artifact edit: wrong number of arguments\n%s", artifactUsage)
	}
	name := pos[0]
	if strings.TrimSpace(*why) == "" {
		return fmt.Errorf("artifact edit %s: give the why of the edit with -m \"<why>\"", name)
	}
	if err := checkEditName(store, "edit", name); err != nil {
		return err
	}
	editor := os.Getenv("EDITOR")
	if strings.TrimSpace(editor) == "" {
		return errors.New("artifact edit: EDITOR is not set; set it to the editor to start, such as \"code --wait\"")
	}

	newest, found, err := store.NewestThatCounts(name)
	if err != nil {
		return err
	}
	var before []byte
	if found {
		if newest.IsPointer() {
			return fmt.Errorf("artifact edit %s: revision %d is a pointer (storage kind %s), and Loom keeps no content of it, so the editor is not started and no revision is added", name, newest.Number, newest.StorageKind)
		}
		if before, err = os.ReadFile(artifacts.Path(newest.Digest)); err != nil {
			return fmt.Errorf("artifact %s@%d: %w", name, newest.Number, err)
		}
		if !utf8.Valid(before) {
			return fmt.Errorf("artifact edit %s: revision %d is not text in UTF-8, so the editor is not started and no revision is added", name, newest.Number)
		}
	}
	path, err := writeEditFile(name, before)
	if err != nil {
		return err
	}
	keep := false
	defer func() {
		if !keep {
			os.Remove(path)
		}
	}()
	if err := startEditor(editor, path); err != nil {
		return fmt.Errorf("artifact edit %s: the editor %q ended with an error, so no revision is added: %w", name, editor, err)
	}
	after, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("artifact edit %s: %w", name, err)
	}
	switch {
	case len(after) == 0:
		return fmt.Errorf("artifact edit %s: the saved file is empty, so no revision is added", name)
	case bytes.Equal(after, before):
		fmt.Fprintf(out, "artifact %s: nothing changed, so no revision is added\n", name)
		return nil
	case !utf8.Valid(after):
		keep = true
		return fmt.Errorf("artifact edit %s: the saved file is not text in UTF-8, so no revision is added; the file is kept at %s", name, path)
	}
	digest, err := artifacts.Put(after)
	if err != nil {
		keep = true
		return fmt.Errorf("artifact edit %s: %w; the saved file is kept at %s", name, err, path)
	}
	rev, err := store.AddPersonRevision(kernel.Revision{Artifact: name, Digest: digest, MediaType: editMediaType, Why: *why})
	if err != nil {
		keep = true
		return fmt.Errorf("artifact edit %s: %w; the saved file is kept at %s", name, err, path)
	}
	fmt.Fprintf(out, "%s@%d\n", rev.Artifact, rev.Number)
	return nil
}

// checkEditName, with the word of the command, refuses a name that is not the name of a project artifact.
// A run's own artifact, <run>/<name>, gets its own message: only its run
// writes it.
func checkEditName(store *kernel.SQLite, command, name string) error {
	if runID, _, ok := strings.Cut(name, "/"); ok {
		if _, found, err := store.Get(runID); err != nil {
			return err
		} else if found {
			return fmt.Errorf("artifact %s %s: this is an artifact of the run %s, and a run writes its own artifacts; %s takes a project artifact", command, name, runID, command)
		}
	}
	return kernel.CheckProjectArtifactName(name)
}

// writeEditFile writes the content that the editor opens to a new temporary
// file, and returns its path.
func writeEditFile(name string, content []byte) (string, error) {
	f, err := os.CreateTemp("", "loom-"+name+"-*")
	if err != nil {
		return "", fmt.Errorf("artifact edit %s: %w", name, err)
	}
	_, err = f.Write(content)
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		os.Remove(f.Name())
		return "", fmt.Errorf("artifact edit %s: %w", name, err)
	}
	return f.Name(), nil
}

// startEditor starts the value of EDITOR with the file as the last argument,
// and waits. The value is read by sh, as git reads it, so that it can hold
// arguments, such as "code --wait", and a quoted path. The editor gets the
// terminal of loom.
func startEditor(editor, path string) error {
	cmd := exec.Command("sh", "-c", editor+` "$@"`, editor, path)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	return cmd.Run()
}

// listProjectArtifacts runs loom artifact list with no name. It prints each
// project artifact with the number of its newest revision, and no artifact
// of a run.
func listProjectArtifacts(store *kernel.SQLite, out io.Writer) error {
	newest, err := store.ProjectArtifacts()
	if err != nil {
		return err
	}
	if len(newest) == 0 {
		_, err := fmt.Fprintln(out, "no project artifact")
		return err
	}
	w := tabwriter.NewWriter(out, 0, 4, 2, ' ', 0)
	fmt.Fprintln(w, "ARTIFACT\tNEWEST\tTIME")
	for _, v := range newest {
		fmt.Fprintf(w, "%s\t%d\t%s\n", v.Artifact, v.Number, v.Time)
	}
	return w.Flush()
}

// listRunArtifacts runs loom artifact list --run <run>. It prints a header
// line, then one line for each revision that the run took in when it started,
// the question, the prompt and the snapshot first and the memories after
// them, then one line for each revision that a step of the run wrote, in the
// order of the writes. A line holds the address, the number, in or out, the
// step or a hyphen, and the media type. A run that took in nothing and wrote
// nothing gets the line no artifact. A name beside --run is refused.
func listRunArtifacts(store *kernel.SQLite, args []string, out io.Writer) error {
	var runID string
	var names []string
	for i := 0; i < len(args); i++ {
		if args[i] != "--run" {
			names = append(names, args[i])
			continue
		}
		if i+1 >= len(args) {
			return fmt.Errorf("artifact list: --run needs a run\n%s", artifactUsage)
		}
		i++
		runID = args[i]
	}
	if len(names) > 0 {
		return fmt.Errorf("artifact list: --run takes no name, but %q is given\n%s", names[0], artifactUsage)
	}
	r, ok, err := store.Get(runID)
	if err != nil {
		return err
	}
	if !ok {
		return fmt.Errorf("run %s: not found", runID)
	}
	entries, err := store.Journal(r.ID)
	if err != nil {
		return err
	}
	bound, err := kernel.ReadBoundMemory(entries)
	if err != nil {
		return err
	}
	type line struct {
		address, number, way, step, mediaType string
	}
	var lines []line
	// What the run took in: its own artifacts of the start, then each memory
	// that was bound to a revision when the run started, once for each
	// revision. A memory bound to a name with no revision took in nothing.
	took, err := store.TookIn(r.ID)
	if err != nil {
		return err
	}
	for _, v := range took {
		lines = append(lines, line{kernel.Address(v.Artifact), strconv.Itoa(v.Number), "in", "-", v.MediaType})
	}
	seen := map[string]bool{}
	for _, name := range slices.Sorted(maps.Keys(bound)) {
		m := bound[name]
		if m.Empty() {
			continue
		}
		key := fmt.Sprintf("%s@%d", m.Artifact, m.Revision)
		if seen[key] {
			continue
		}
		seen[key] = true
		revs, err := store.Revisions(m.Artifact)
		if err != nil {
			return err
		}
		if m.Revision < 1 || m.Revision > len(revs) {
			return fmt.Errorf("run %s: the memory %s took in %s, which has no revision %d", r.ID, name, m.Artifact, m.Revision)
		}
		lines = append(lines, line{kernel.Address(m.Artifact), strconv.Itoa(m.Revision), "in", "-", revs[m.Revision-1].MediaType})
	}
	// What a run that goes on from an earlier one took over from its steps.
	taken, err := store.TakenThings(r.ID)
	if err != nil {
		return err
	}
	for _, v := range taken {
		lines = append(lines, line{kernel.Address(v.Artifact), strconv.Itoa(v.Revision), "in", v.Step, v.MediaType})
	}
	wrote, err := store.RunRevisions(r.ID)
	if err != nil {
		return err
	}
	for _, v := range wrote {
		lines = append(lines, line{kernel.Address(v.Artifact), strconv.Itoa(v.Number), "out", v.Step, v.MediaType})
	}
	if len(lines) == 0 {
		_, err := fmt.Fprintln(out, "no artifact")
		return err
	}
	w := tabwriter.NewWriter(out, 0, 4, 2, ' ', 0)
	fmt.Fprintln(w, "ARTIFACT\tREVISION\tWAY\tSTEP\tMEDIA TYPE")
	for _, l := range lines {
		fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\n", l.address, l.number, l.way, l.step, l.mediaType)
	}
	return w.Flush()
}

// defaultMediaType is the media type of a file with an ending that the list
// of endingMediaTypes does not hold.
const defaultMediaType = "application/octet-stream"

// endingMediaTypes maps the ending of a file name, in lowercase letters and
// with no dot, to its media type. The list is the same on every machine.
var endingMediaTypes = map[string]string{
	"md":   "text/markdown",
	"txt":  "text/plain; charset=utf-8",
	"json": "application/json",
	"html": "text/html",
	"csv":  "text/csv",
	"yaml": "application/yaml",
	"yml":  "application/yaml",
	"pdf":  "application/pdf",
	"png":  "image/png",
	"jpg":  "image/jpeg",
	"jpeg": "image/jpeg",
	"gif":  "image/gif",
	"webp": "image/webp",
	"svg":  "image/svg+xml",
	"mp4":  "video/mp4",
	"webm": "video/webm",
	"mov":  "video/quicktime",
	"mp3":  "audio/mpeg",
	"m4a":  "audio/mp4",
	"wav":  "audio/wav",
	"ogg":  "audio/ogg",
	"flac": "audio/flac",
}

// mediaTypeOfFile returns the media type that the ending of the file name
// gives.
func mediaTypeOfFile(path string) string {
	ending := strings.ToLower(strings.TrimPrefix(filepath.Ext(path), "."))
	if mediaType, ok := endingMediaTypes[ending]; ok {
		return mediaType
	}
	return defaultMediaType
}

// factFlags collects each --fact <name>=<value>.
type factFlags map[string]string

func (f factFlags) String() string { return "" }

func (f factFlags) Set(text string) error {
	name, value, ok := strings.Cut(text, "=")
	if !ok {
		return fmt.Errorf("the fact %q is written as <name>=<value>, with an equals sign", text)
	}
	if _, given := f[name]; given {
		return fmt.Errorf("the fact %q is given twice", name)
	}
	f[name] = value
	return nil
}

// addArtifact runs loom artifact add <name> <source> -m <why>. It adds the
// next revision of the project artifact, made by a person, with the facts of
// --fact. For a git or an OCI source the revision is a pointer (addPointer).
// For a local file it holds the bytes of the file, and for a web page a
// capture: a copy of the bytes that the server sent, with the address as the
// source. The media type is that of --media-type, or else of the ending of the
// file name or the one that the server names. It prints the address and the
// number of the revision, and the word capture for a web page. When nothing differs from the newest revision
// (unchanged), it adds nothing and says so. Every refusal comes before the
// first write, and no message holds the login of an address.
func addArtifact(ctx context.Context, store *kernel.SQLite, artifacts kernel.Artifacts, args []string, out io.Writer) (err error) {
	// A text with a login that is no source, such as one with a mistyped
	// start, is read as a path or a name, which a message repeats. A web
	// address holds no login, and a message names it as typed.
	var src kernel.Source
	defer func() {
		if err != nil && src.Type != kernel.SourceWeb {
			if text := err.Error(); kernel.WithoutLogin(text) != text {
				err = errors.New(kernel.WithoutLogin(text))
			}
		}
	}()
	fs := flag.NewFlagSet("artifact add", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	why := fs.String("m", "", "")
	mediaType := fs.String("media-type", "", "")
	facts := factFlags{}
	fs.Var(facts, "fact", "")
	pos, err := parseInterspersed(fs, args)
	if err != nil {
		return fmt.Errorf("artifact add: %w\n%s", err, artifactUsage)
	}
	if len(pos) != 2 {
		return fmt.Errorf("artifact add: wrong number of arguments\n%s", artifactUsage)
	}
	name, text := pos[0], pos[1]
	if strings.TrimSpace(*why) == "" {
		return fmt.Errorf("artifact add %s: give the why of the add with -m \"<why>\"", name)
	}
	if err := checkEditName(store, "add", name); err != nil {
		return err
	}
	if err := kernel.CheckFacts(facts); err != nil {
		return fmt.Errorf("artifact add %s: %w", name, err)
	}
	src, err = kernel.ParseSource(text)
	if err != nil {
		return fmt.Errorf("artifact add %s: %w", name, err)
	}
	if _, ok := storageKinds[string(src.Type)]; ok {
		if *mediaType != "" {
			return fmt.Errorf("artifact add %s: a pointer has the media type of its record, so --media-type is refused", name)
		}
		return addPointer(ctx, store, src, kernel.Revision{Artifact: name, Why: *why, Facts: facts}, out)
	}
	read := readFile
	if src.Type == kernel.SourceWeb {
		read = webReader.Read
	}
	content, sourceType, err := read(ctx, src.Text)
	if err != nil {
		return fmt.Errorf("artifact add %s: %w", name, err)
	}
	if *mediaType == "" {
		*mediaType = sourceType
	}
	revs, err := store.Revisions(name)
	if err != nil {
		return fmt.Errorf("artifact add %s: %w", name, err)
	}
	digest, err := artifacts.Put(content)
	if err != nil {
		return fmt.Errorf("artifact add %s: %w", name, err)
	}
	v := kernel.Revision{Artifact: name, Digest: digest, MediaType: *mediaType, Why: *why, Facts: facts, StorageKind: kernel.StorageFile}
	word := ""
	if src.Type == kernel.SourceWeb {
		v.Source, word = src.Text, " capture"
	}
	if unchanged(revs, v) {
		return sayUnchanged(out, name)
	}
	rev, err := store.AddPersonRevision(v)
	if err != nil {
		return fmt.Errorf("artifact add %s: %w", name, err)
	}
	fmt.Fprintf(out, "%s@%d%s\n", kernel.Address(rev.Artifact), rev.Number, word)
	return nil
}

// readFile returns the content of a local file and the media type that the
// ending of its name gives. It refuses a folder and an empty file.
func readFile(_ context.Context, path string) ([]byte, string, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, "", err
	}
	if info.IsDir() {
		return nil, "", fmt.Errorf("%s is a folder, and add takes a file", path)
	}
	content, err := os.ReadFile(path)
	if err != nil {
		return nil, "", err
	}
	if len(content) == 0 {
		return nil, "", fmt.Errorf("the file %s is empty", path)
	}
	return content, mediaTypeOfFile(path), nil
}

// storageKinds reads the record of a pointer, for each storage kind of one. A
// source of a pointer has the type with the same name.
var storageKinds = map[string]kernel.StorageKind{
	kernel.StorageGit: kernel.GitKind{},
	kernel.StorageOCI: kernel.OCIKind{},
}

// webReader reads a web page for a capture, with the limits of the spec.
var webReader = kernel.WebReader{}

// addPointer adds a git commit or an OCI artifact as the next revision of the
// artifact of v: a pointer with the place, the content id that the name stands
// for now and the source as typed. No content is stored. It prints the address, the
// number, the storage kind and the content id, or that nothing changed.
func addPointer(ctx context.Context, store *kernel.SQLite, src kernel.Source, v kernel.Revision, out io.Writer) error {
	p, err := storageKinds[string(src.Type)].Resolve(ctx, src)
	if err != nil {
		return fmt.Errorf("artifact add %s: %w", v.Artifact, err)
	}
	v.Digest, v.MediaType = p.ContentID, p.MediaType
	v.StorageKind, v.Place, v.Source = string(src.Type), p.Place, src.Text
	revs, err := store.Revisions(v.Artifact)
	if err != nil {
		return fmt.Errorf("artifact add %s: %w", v.Artifact, err)
	}
	if unchanged(revs, v) {
		return sayUnchanged(out, v.Artifact)
	}
	rev, err := store.AddPersonRevision(v)
	if err != nil {
		return fmt.Errorf("artifact add %s: %w", v.Artifact, err)
	}
	fmt.Fprintf(out, "%s@%d %s %s\n", kernel.Address(rev.Artifact), rev.Number, rev.StorageKind, rev.Digest)
	return nil
}

// unchanged says whether v holds what the newest of the revisions holds: the
// digest, the media type, the facts of the person, the storage kind, the place
// and the source. The why does not count.
func unchanged(revs []kernel.Revision, v kernel.Revision) bool {
	if len(revs) == 0 {
		return false
	}
	newest := revs[len(revs)-1]
	return newest.Digest == v.Digest && newest.MediaType == v.MediaType && maps.Equal(newest.Facts, v.Facts) &&
		newest.StorageKind == v.StorageKind && newest.Place == v.Place && newest.Source == v.Source
}

// sayUnchanged says that the add of the artifact added no revision.
func sayUnchanged(out io.Writer, name string) error {
	_, err := fmt.Fprintf(out, "artifact %s: nothing changed, so no revision is added\n", name)
	return err
}
