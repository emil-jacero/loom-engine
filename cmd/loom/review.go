package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/emil-jacero/loom-engine/internal/kernel"
)

// review runs loom review <run> <artifact>: it starts the page of the
// artifact, waits for its one result, and stores the records of that
// result with one append (assumption A9). An approve stores a record of
// kind accept on the artifact, then the comments. A feedback stores the
// comments. A page that is closed with no decision stores nothing. The
// command changes neither the run nor its journal, so it works on a run
// in any status. It stops the page when the records are stored, and when
// the command ends. It prints each marked comment of the result and the
// command to review again.
func review(ctx context.Context, store *kernel.SQLite, runner kernel.Dagger, args []string, out io.Writer) error {
	if len(args) != 2 {
		return errors.New("usage: loom review <run> <artifact>")
	}
	fr, err := loadFeedbackRun(store, args[0])
	if err != nil {
		return err
	}
	shown, err := fr.find(args[1])
	if err != nil {
		return err
	}
	methods := fr.run.Topology.Feedback.Artifacts[shown.ref.Name].Methods
	method, ok := firstPage(methods)
	if !ok {
		return fmt.Errorf("artifact %s has no page, because it does not list %s (methods: %s)",
			shown.ref.Name, kernel.MethodName(kernel.MethodAnnotate), strings.Join(kernel.MethodKinds(methods), ", "))
	}
	module, err := pageModuleRef(method.Module)
	if err != nil {
		return fmt.Errorf("the page of artifact %s: %w", shown.ref.Name, err)
	}

	const left = "no feedback was given, and nothing is saved"
	page, err := startPage(ctx, store, runner, fr, method.Function, module, shown, out)
	if err != nil {
		return interrupted(ctx, err, left)
	}
	defer page.Close()

	res, rows, err := fr.waitPage(ctx, page, shown)
	if err != nil {
		return interrupted(ctx, err, left)
	}
	if res.Result == kernel.PageNone {
		page.Close()
		fmt.Fprintf(out, "no feedback was given on %s\n", shown.ref.Name)
		return nil
	}
	if res.Result == kernel.PageApprove {
		accept, err := fr.checkedRow(kernel.FeedbackRecord{
			Target: kernel.Target{Artifact: shown.ref.Name},
			Kind:   kernel.FeedbackAccept, Author: kernel.Author{Kind: kernel.AuthorPerson},
		}, true)
		if err != nil {
			return fmt.Errorf("the page's result: the accept: %w; nothing is saved", err)
		}
		rows = append([]kernel.FeedbackRow{accept}, rows...)
	}
	if len(rows) == 0 {
		page.Close()
		fmt.Fprintf(out, "the page handed in no comment on %s, and nothing is saved\n", shown.ref.Name)
		return nil
	}
	ids, err := store.AddFeedback(rows)
	if err != nil {
		var refused *kernel.RefusedRow
		if errors.As(err, &refused) {
			// The accept comes first and is not a record of the page.
			n := refused.Index - (len(rows) - len(res.Records))
			return fmt.Errorf("the page's result: record %d: %w; nothing is saved", n, refused.Err)
		}
		return err
	}
	page.Close()

	for _, id := range ids {
		fmt.Fprintln(out, id)
	}
	printMarked(out, fr.run.ID, shown.ref.Name, rows, ids)
	return nil
}
