package main

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"text/tabwriter"
	"unicode/utf8"

	"github.com/emil-jacero/loom-engine/internal/kernel"
)

const artifactUsage = `usage:
  loom artifact edit <name> -m "<why>"
  loom artifact show <name>[@<revision>]
  loom artifact list [<name>]`

// artifact runs the commands on the revisions of an artifact. edit takes a
// project artifact only. show and list <name> take a project artifact or a
// run's own artifact, <run>/<name>. list with no name prints the project
// artifacts.
func artifact(store *kernel.SQLite, artifacts kernel.Artifacts, args []string, out io.Writer) error {
	if len(args) >= 1 && args[0] == "edit" {
		return editArtifact(store, artifacts, args[1:], out)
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
	case "list":
		return listRevisions(store, args[1], out)
	default:
		return fmt.Errorf("unknown artifact command %q\n%s", args[0], artifactUsage)
	}
}

// showRevision prints the content of one revision and nothing else: the
// revision after the last @, or the newest one. An @ that is not followed by
// digits only is part of the name.
func showRevision(store *kernel.SQLite, artifacts kernel.Artifacts, arg string, out io.Writer) error {
	name, number := arg, -1
	if i := strings.LastIndex(arg, "@"); i >= 0 && isDigits(arg[i+1:]) {
		n, err := strconv.Atoi(arg[i+1:])
		if err != nil {
			return fmt.Errorf("artifact %s: no revision %s", arg[:i], arg[i+1:])
		}
		name, number = arg[:i], n
	}
	revs, err := revisionsOf(store, name)
	if err != nil {
		return err
	}
	rev := revs[len(revs)-1]
	if number >= 0 {
		if number < 1 || number > len(revs) {
			return fmt.Errorf("artifact %s: no revision %d (the newest is %d)", name, number, len(revs))
		}
		rev = revs[number-1]
	}
	content, err := os.ReadFile(artifacts.Path(rev.Digest))
	if err != nil {
		return fmt.Errorf("artifact %s@%d: %w", name, rev.Number, err)
	}
	_, err = out.Write(content)
	return err
}

// listRevisions prints each revision of an artifact, oldest first.
func listRevisions(store *kernel.SQLite, name string, out io.Writer) error {
	revs, err := revisionsOf(store, name)
	if err != nil {
		return err
	}
	w := tabwriter.NewWriter(out, 0, 4, 2, ' ', 0)
	fmt.Fprintln(w, "REVISION\tTIME\tMAKER\tDIGEST\tWHY")
	for _, v := range revs {
		maker := v.Maker
		if v.Maker == kernel.MakerRun {
			maker = v.Run + "/" + v.Step
		}
		// A why is printed on one line, so that each revision is one line.
		why := strings.Join(strings.Fields(v.Why), " ")
		fmt.Fprintf(w, "%d\t%s\t%s\t%s\t%s\n", v.Number, v.Time, maker, v.Digest, why)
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
	if err := checkEditName(store, name); err != nil {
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
	rev, err := store.AddPersonRevision(name, digest, editMediaType, *why)
	if err != nil {
		keep = true
		return fmt.Errorf("artifact edit %s: %w; the saved file is kept at %s", name, err, path)
	}
	fmt.Fprintf(out, "%s@%d\n", rev.Artifact, rev.Number)
	return nil
}

// checkEditName refuses a name that is not the name of a project artifact.
// A run's own artifact, <run>/<name>, gets its own message: only its run
// writes it.
func checkEditName(store *kernel.SQLite, name string) error {
	if runID, _, ok := strings.Cut(name, "/"); ok {
		if _, found, err := store.Get(runID); err != nil {
			return err
		} else if found {
			return fmt.Errorf("artifact edit %s: this is an artifact of the run %s, and a run writes its own artifacts; edit takes a project artifact", name, runID)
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
