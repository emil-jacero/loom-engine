package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"text/tabwriter"

	"github.com/emil-jacero/loom-engine/internal/kernel"
)

const artifactUsage = `usage:
  loom artifact show <name>[@<revision>]
  loom artifact list <name>`

// artifact runs the commands that read the revisions of an artifact. A name
// is a project artifact or a run's own artifact, <run>/<name>.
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

// editArtifact is a compile-only stub of loom artifact edit (slice S4).
func editArtifact(store *kernel.SQLite, artifacts kernel.Artifacts, args []string, out io.Writer) error {
	panic("not implemented")
}

// listProjectArtifacts is a compile-only stub of loom artifact list with no
// name (slice S4).
func listProjectArtifacts(store *kernel.SQLite, out io.Writer) error {
	panic("not implemented")
}
