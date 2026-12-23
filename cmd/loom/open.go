package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/emil-jacero/loom-engine/internal/kernel"
)

// open runs loom open <run>: it starts the page of the waiting review gate
// on the artifact that the gate shows, waits for its one result, and saves
// the answer and the records of that result in one transaction, through
// AnswerGate with the method annotate. A gate with no page is refused. It
// stops the page when the result is saved, and when the command ends. It
// prints each marked comment of the result and the command to review the
// artifact again.
func open(ctx context.Context, store *kernel.SQLite, runner kernel.Dagger, args []string, out io.Writer) error {
	if len(args) != 1 {
		return errors.New("usage: loom open <run>")
	}
	target, err := reviewTargetOf(store, args[0])
	if err != nil {
		return err
	}
	fr, r, gatePage, shown := target.fr, target.fr.run, target.page, target.shown

	left := fmt.Sprintf("no answer was given, and run %s still waits at %s", r.ID, r.State)
	page, err := target.start(ctx, store, runner)
	if err != nil {
		return interrupted(ctx, err, left)
	}
	fmt.Fprintf(out, "page: http://%s\n", page.Addr)
	defer page.Close()

	res, rows, err := fr.waitPage(ctx, page, shown)
	if err != nil {
		if ctx.Err() != nil {
			return interrupted(ctx, err, left)
		}
		return fmt.Errorf("%w; run %s still waits at %s", err, r.ID, r.State)
	}
	if res.Result == kernel.PageNone {
		page.Close()
		fmt.Fprintf(out, "no answer was given: run %s still waits at %s\n", r.ID, r.State)
		return nil
	}
	answer := gatePage.Results[res.Result]
	ids, err := store.AnswerGate(r.ID, kernel.GateAnswer{
		Method: kernel.MethodAnnotate, Answer: answer, Comment: res.Comment, Rows: rows,
	})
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
	// The gate does not wait any more, so the page of the artifact is
	// opened again with loom review.
	printMarked(out, r.ID, shown.ref.Name, rows, ids)
	return nil
}

// pageModuleRef resolves the module reference of a page. A remote
// Git reference is returned verbatim. An absolute local path (resolved when a
// manifest workflow started) is verified on disk. Any other reference is
// refused.
func pageModuleRef(ref string) (string, error) {
	if kernel.IsRemoteModuleRef(ref) {
		return ref, nil
	}
	if filepath.IsAbs(ref) {
		info, err := os.Stat(ref)
		if err != nil || !info.IsDir() {
			return "", fmt.Errorf("no module %q", ref)
		}
		return ref, nil
	}
	return "", fmt.Errorf("no module %q: a page module is a remote Git reference or an absolute path", ref)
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

// reviewTarget is the page of the waiting review gate of a run, resolved:
// what loom open and the viewer need to start it. loom open and the viewer
// share it.
type reviewTarget struct {
	fr     feedbackRun
	step   kernel.Step
	page   kernel.ReviewPage
	shown  deliveredArtifact
	module string // the page's module, checked
}

// reviewTargetOf resolves the page of the review gate at which the run id
// waits. A run that does not wait at a gate, and a gate with no page, are
// refused, and so is a page whose artifact no step delivered or whose
// module is not there.
func reviewTargetOf(store *kernel.SQLite, id string) (reviewTarget, error) {
	fr, err := loadFeedbackRun(store, id)
	if err != nil {
		return reviewTarget{}, err
	}
	r := fr.run
	step, _ := r.Topology.Step(r.State)
	if r.Status != kernel.Waiting || step.Kind != kernel.KindGate {
		return reviewTarget{}, fmt.Errorf("run %s: not waiting for an answer (status %s at %s)", r.ID, r.Status, r.State)
	}
	gatePage, ok := step.GatePage()
	shows := step.GateShows()
	if !ok || len(shows) == 0 {
		return reviewTarget{}, fmt.Errorf("run %s: gate %s has no page", r.ID, step.ID)
	}
	// ParseManifest lets a page show exactly one artifact.
	shown, err := fr.find(shows[0])
	if err != nil {
		return reviewTarget{}, fmt.Errorf("the page of gate %s: %w", step.ID, err)
	}
	module, err := pageModuleRef(gatePage.Module)
	if err != nil {
		return reviewTarget{}, fmt.Errorf("the page of gate %s: %w", step.ID, err)
	}
	return reviewTarget{fr: fr, step: step, page: gatePage, shown: shown, module: module}, nil
}

// start starts the page of the target, and prints nothing. The caller
// closes the page.
func (t reviewTarget) start(ctx context.Context, store *kernel.SQLite, runner kernel.Dagger) (*kernel.Page, error) {
	return openPage(ctx, store, runner, t.fr, t.page.Function, t.module, t.shown)
}

// openPage starts the page function of a module on the artifact shown, from
// the module's folder or remote reference. The page is handed the marked
// comments of the run on the artifact's name that no record repairs
// (assumption A21). The caller closes the page.
func openPage(ctx context.Context, store *kernel.SQLite, runner kernel.Dagger, fr feedbackRun, function string,
	module string, shown deliveredArtifact) (*kernel.Page, error) {
	comments, err := fr.handedComments(store, shown.ref.Name)
	if err != nil {
		return nil, err
	}
	sayEngine(runner)
	return runner.OpenPage(ctx, kernel.PageRequest{
		Module: module, Function: function,
		Artifact: fr.artifacts.Path(shown.ref.Digest), Name: shown.ref.Name,
		Comments: comments,
	})
}

// startPage starts a page as openPage does and prints the page's address.
// The caller closes the page.
func startPage(ctx context.Context, store *kernel.SQLite, runner kernel.Dagger, fr feedbackRun, function string,
	module string, shown deliveredArtifact, out io.Writer) (*kernel.Page, error) {
	page, err := openPage(ctx, store, runner, fr, function, module, shown)
	if err != nil {
		return nil, err
	}
	fmt.Fprintf(out, "page: http://%s\n", page.Addr)
	return page, nil
}

// shownComment is one record of the file of --comments: a stored record in
// the record format, with its id (assumption A16).
type shownComment struct {
	ID string `json:"id"`
	kernel.FeedbackRecord
}

// handedComments returns the file of --comments for a page of the artifact
// name: every record of the run that holds the mark, targets that name, and
// is named by no record in repeats, oldest first, as {"records": [...]}. A
// run with no such record gives nil, and the page gets no --comments.
func (fr feedbackRun) handedComments(store *kernel.SQLite, name string) ([]byte, error) {
	rows, err := store.Feedback(fr.run.ID)
	if err != nil {
		return nil, err
	}
	repaired := map[string]bool{}
	for _, r := range rows {
		if r.Repeats != "" {
			repaired[r.Repeats] = true
		}
	}
	var records []shownComment
	for _, r := range rows {
		if r.Failed == "" || repaired[r.ID] || r.Digest == "" || fr.artifactName(r) != name {
			continue
		}
		sel, err := rowSelector(r)
		if err != nil {
			return nil, err
		}
		records = append(records, shownComment{ID: r.ID, FeedbackRecord: kernel.FeedbackRecord{
			Target: kernel.Target{Artifact: name, Selector: sel},
			Kind:   r.Kind, Scope: r.Scope, Value: r.Value, Reason: r.Reason,
			Repeats: r.Repeats, Author: r.Author, Failed: r.Failed,
		}})
	}
	if len(records) == 0 {
		return nil, nil
	}
	return marshalPlain(map[string]any{"records": records})
}

// rowSelector decodes the selector of a stored row, or gives nil for a row
// with none.
func rowSelector(r kernel.FeedbackRow) (*kernel.Selector, error) {
	if len(r.Selector) == 0 || string(r.Selector) == "null" {
		return nil, nil
	}
	var sel kernel.Selector
	if err := json.Unmarshal(r.Selector, &sel); err != nil {
		return nil, fmt.Errorf("feedback %s: selector: %w", r.ID, err)
	}
	return &sel, nil
}

// printMarked prints each stored row that holds the mark, with its id, its
// quote and its reason, then the command that opens the page of the
// artifact again (assumption A20). ids are the ids of rows, in order.
func printMarked(out io.Writer, run, name string, rows []kernel.FeedbackRow, ids []string) {
	marked := false
	for i, r := range rows {
		if r.Failed == "" || i >= len(ids) {
			continue
		}
		quote := ""
		if sel, err := rowSelector(r); err == nil && sel != nil {
			quote = sel.Quote
		}
		fmt.Fprintf(out, "marked: %s on the quote %q: %s\n", ids[i], quote, r.Failed)
		marked = true
	}
	if marked {
		fmt.Fprintf(out, "review again, to attach each marked comment to a passage: loom review %s %s\n", run, name)
	}
}

// waitPage waits for the one result of a page and checks it. An approve
// and a feedback come back with the rows of their records, each checked
// by pageRow. A none comes back with no rows. An unknown result, and a
// result with a refused record, give an error, and nothing of the result
// is to be saved.
func (fr feedbackRun) waitPage(ctx context.Context, page *kernel.Page, shown deliveredArtifact) (kernel.PageResult, []kernel.FeedbackRow, error) {
	res, err := page.Result(ctx)
	if err != nil {
		return res, nil, err
	}
	switch res.Result {
	case kernel.PageApprove, kernel.PageFeedback:
	case kernel.PageNone:
		return res, nil, nil
	default:
		return res, nil, fmt.Errorf("the page handed in the unknown result %q (results: %s, %s, %s); nothing is saved",
			res.Result, kernel.PageApprove, kernel.PageFeedback, kernel.PageNone)
	}
	rows := make([]kernel.FeedbackRow, 0, len(res.Records))
	for i, raw := range res.Records {
		row, err := fr.pageRow(shown, raw)
		if err != nil {
			return res, nil, fmt.Errorf("the page's result: record %d: %w; nothing is saved", i+1, err)
		}
		rows = append(rows, row)
	}
	return res, rows, nil
}

// interrupted turns the error of an interrupted command into one that says
// what is left: nothing was stored.
func interrupted(ctx context.Context, err error, left string) error {
	if ctx.Err() != nil {
		return fmt.Errorf("interrupted: %s", left)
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
