package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/emil-jacero/loom-engine/internal/kernel"
)

// open runs loom open <run>: it starts the page of the waiting gate, waits
// for its one result, and saves the answer and the records of that result
// in one transaction. It stops the page when the result is saved, and when
// the command ends.
func open(ctx context.Context, store *kernel.SQLite, runner kernel.Dagger, args []string, out io.Writer) error {
	if len(args) != 1 {
		return errors.New("usage: loom open <run>")
	}
	fr, err := loadFeedbackRun(store, args[0])
	if err != nil {
		return err
	}
	r := fr.run
	step, _ := r.Topology.Step(r.State)
	if r.Status != kernel.Waiting || step.Kind != kernel.KindGate {
		return fmt.Errorf("run %s: not waiting for an answer (status %s at %s)", r.ID, r.Status, r.State)
	}
	method, ok := firstPage(step.Methods)
	if !ok {
		return fmt.Errorf("run %s: gate %s has no page, because it does not list %s (methods: %s)",
			r.ID, step.ID, kernel.MethodName(kernel.MethodAnnotate), strings.Join(kernel.MethodKinds(step.Methods), ", "))
	}
	// ParseTopology lets a page at a gate name exactly one input.
	shown, err := fr.find(method.Inputs[0])
	if err != nil {
		return fmt.Errorf("the page of gate %s: %w", step.ID, err)
	}
	module, err := modulePath(method.Module)
	if err != nil {
		return fmt.Errorf("the page of gate %s: %w", step.ID, err)
	}

	page, err := runner.OpenPage(ctx, kernel.PageRequest{
		Module: module, Function: method.Function,
		Artifact: fr.artifacts.Path(shown.ref.Digest), Name: shown.ref.Name,
	})
	if err != nil {
		return interrupted(ctx, r, err)
	}
	defer page.Close()
	fmt.Fprintf(out, "page: http://%s\n", page.Addr)

	res, err := page.Result(ctx)
	if err != nil {
		return interrupted(ctx, r, err)
	}
	var answer string
	switch res.Result {
	case kernel.PageApprove, kernel.PageFeedback:
		answer = method.Results[res.Result]
	case kernel.PageNone:
		page.Close()
		fmt.Fprintf(out, "no answer was given: run %s still waits at %s\n", r.ID, r.State)
		return nil
	default:
		return fmt.Errorf("the page handed in the unknown result %q (results: %s, %s, %s); run %s still waits at %s",
			res.Result, kernel.PageApprove, kernel.PageFeedback, kernel.PageNone, r.ID, r.State)
	}
	rows := make([]kernel.FeedbackRow, 0, len(res.Records))
	for i, raw := range res.Records {
		row, err := fr.pageRow(shown, raw)
		if err != nil {
			return fmt.Errorf("the page's result: record %d: %w; nothing is saved", i+1, err)
		}
		rows = append(rows, row)
	}
	ids, err := store.AnswerFromPage(r.ID, answer, res.Comment, rows...)
	if err != nil {
		var refused *kernel.RefusedRow
		if errors.As(err, &refused) {
			return fmt.Errorf("the page's result: %w; nothing is saved", refused)
		}
		return err
	}
	page.Close()

	r, _, err = store.Get(r.ID)
	if err != nil {
		return err
	}
	fmt.Fprintf(out, "%s: %s at %s\n", r.ID, r.Status, r.State)
	for _, id := range ids {
		fmt.Fprintln(out, id)
	}
	return nil
}

// firstPage returns the first method of the kind annotate in a list.
func firstPage(methods []kernel.Method) (kernel.Method, bool) {
	for _, m := range methods {
		if m.Kind == kernel.MethodAnnotate {
			return m, true
		}
	}
	return kernel.Method{}, false
}

// interrupted says that an interrupted command stored nothing.
func interrupted(ctx context.Context, r kernel.Run, err error) error {
	if ctx.Err() != nil {
		return fmt.Errorf("interrupted: no answer was given, and run %s still waits at %s", r.ID, r.State)
	}
	return err
}

// pageRow checks one record that a page handed in and returns the row to
// store. A page hands in comments on the one artifact it showed, for a
// person. The record then gets the record check for a page: a comment
// whose quote is not found exactly once is kept and marked, and every
// other fault refuses it, as it refuses a record from a file.
func (fr feedbackRun) pageRow(shown deliveredArtifact, raw json.RawMessage) (kernel.FeedbackRow, error) {
	var rec kernel.FeedbackRecord
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&rec); err != nil {
		return kernel.FeedbackRow{}, err
	}
	switch {
	case rec.Kind != kernel.FeedbackComment:
		return kernel.FeedbackRow{}, fmt.Errorf("a page hands in records of kind %q only, not %q", kernel.FeedbackComment, rec.Kind)
	case rec.Author.Kind != kernel.AuthorPerson:
		return kernel.FeedbackRow{}, fmt.Errorf("a page hands in records of the author kind %q only, not %q", kernel.AuthorPerson, rec.Author.Kind)
	case rec.Target.Run != "" || rec.Target.Step != "":
		return kernel.FeedbackRow{}, fmt.Errorf("the record targets a gate, and the page showed the artifact %s", shown.ref.Name)
	case rec.Target.Artifact != shown.ref.Name:
		return kernel.FeedbackRow{}, fmt.Errorf("the record targets the artifact %q, and the page showed %s", rec.Target.Artifact, shown.ref.Name)
	}
	return fr.checkedRow(rec, true)
}
