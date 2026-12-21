package main

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"io"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"text/tabwriter"
	"unicode/utf8"

	"github.com/emil-jacero/loom-engine/internal/kernel"
)

const artifactUsage = `usage:
  loom artifact add <name> <file> -m "<why>" [--fact <name>=<value>]... [--media-type <type>]
  loom artifact facts <name|address>[@<revision>]
  loom artifact edit <name> -m "<why>"
  loom artifact show <name|address>[@<revision>]
  loom artifact list [<name|address>]`

// artifact runs the commands on the revisions of an artifact. add and edit
// take a project artifact only. facts prints the facts of the newest
// revision of a project artifact, or of the revision after the @. show,
// facts and list take a name or an address, loom:<name>, and show and list
// take a project artifact or a run's own artifact, <run>/<name>. list with no name prints the project
// artifacts.
func artifact(store *kernel.SQLite, artifacts kernel.Artifacts, args []string, out io.Writer) error {
	if len(args) >= 1 && args[0] == "edit" {
		return editArtifact(store, artifacts, args[1:], out)
	}
	if len(args) >= 1 && args[0] == "add" {
		return addArtifact(store, artifacts, args[1:], out)
	}
	if len(args) == 1 && args[0] == "list" {
		return listProjectArtifacts(store, out)
	}
	if len(args) != 2 {
		return errors.New(artifactUsage)
	}
	switch args[0] {
	case "show":
		return showRevision(store, artifacts, args[1], out)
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
// kernel, which start with loom., come first. The revision is the one after
// the last @, or the newest one.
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
	return w.Flush()
}

// pickRevision reads <name>[@<number>] or an address, through
// kernel.ParseArtifactRef: the revision after the last @, or the newest
// one. An @ that is not followed by digits only is part of the name. It
// fails for a refused address, for an artifact with no revision and for a
// number that is no revision.
func pickRevision(store *kernel.SQLite, arg string) (string, kernel.Revision, error) {
	name, number, err := kernel.ParseArtifactRef(arg)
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
// digits only is part of the name.
func showRevision(store *kernel.SQLite, artifacts kernel.Artifacts, arg string, out io.Writer) error {
	name, rev, err := pickRevision(store, arg)
	if err != nil {
		return err
	}
	content, err := os.ReadFile(artifacts.Path(rev.Digest))
	if err != nil {
		return fmt.Errorf("artifact %s@%d: %w", name, rev.Number, err)
	}
	_, err = out.Write(content)
	return err
}

// listRevisions prints each revision of an artifact, oldest first. The
// argument is a name or an address, read through kernel.ParseArtifactRef.
func listRevisions(store *kernel.SQLite, arg string, out io.Writer) error {
	name, _, err := kernel.ParseArtifactRef(arg)
	if err != nil {
		return err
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
// as the last argument, and waits. Saved content that is not empty and that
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
		if before, err = os.ReadFile(artifacts.Path(newest.Digest)); err != nil {
			return fmt.Errorf("artifact %s@%d: %w", name, newest.Number, err)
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
	rev, err := store.AddPersonRevision(name, digest, editMediaType, *why, nil)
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

// addArtifact runs loom artifact add <name> <file> -m <why>. It adds the
// bytes of the file as the next revision of the project artifact, made by a
// person, with the facts of --fact and the media type of --media-type, or
// of the ending of the file name. It prints the address and the number of
// the revision. When the content, the media type and the facts equal those
// of the newest revision, it adds nothing and says so. Every refusal comes
// before the first write.
func addArtifact(store *kernel.SQLite, artifacts kernel.Artifacts, args []string, out io.Writer) error {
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
	name, path := pos[0], pos[1]
	if strings.TrimSpace(*why) == "" {
		return fmt.Errorf("artifact add %s: give the why of the add with -m \"<why>\"", name)
	}
	if err := checkEditName(store, "add", name); err != nil {
		return err
	}
	if err := kernel.CheckFacts(facts); err != nil {
		return fmt.Errorf("artifact add %s: %w", name, err)
	}
	info, err := os.Stat(path)
	if err != nil {
		return fmt.Errorf("artifact add %s: %w", name, err)
	}
	if info.IsDir() {
		return fmt.Errorf("artifact add %s: %s is a folder, and add takes a file", name, path)
	}
	content, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("artifact add %s: %w", name, err)
	}
	if len(content) == 0 {
		return fmt.Errorf("artifact add %s: the file %s is empty", name, path)
	}
	if *mediaType == "" {
		*mediaType = mediaTypeOfFile(path)
	}
	revs, err := store.Revisions(name)
	if err != nil {
		return fmt.Errorf("artifact add %s: %w", name, err)
	}
	digest, err := artifacts.Put(content)
	if err != nil {
		return fmt.Errorf("artifact add %s: %w", name, err)
	}
	if n := len(revs); n > 0 {
		newest := revs[n-1]
		if newest.Digest == digest && newest.MediaType == *mediaType && maps.Equal(newest.Facts, map[string]string(facts)) {
			_, err := fmt.Fprintf(out, "artifact %s: nothing changed, so no revision is added\n", name)
			return err
		}
	}
	rev, err := store.AddPersonRevision(name, digest, *mediaType, *why, facts)
	if err != nil {
		return fmt.Errorf("artifact add %s: %w", name, err)
	}
	fmt.Fprintf(out, "%s@%d\n", kernel.Address(rev.Artifact), rev.Number)
	return nil
}
