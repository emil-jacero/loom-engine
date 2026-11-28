package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/emil-jacero/loom-engine/internal/kernel"
)

const feedbackUsage = `usage:
  loom feedback comment <run> <artifact> [flags] "<text>"
  loom feedback rate <run> <artifact> <rating> <value> [flags]
  loom feedback correct <run> <artifact> [flags] "<new value>"
  loom feedback accept <run> <artifact> [flags]
  loom feedback list <run>
  loom feedback import <run> <file>
  loom feedback fields <run>
` + feedbackFlagsUsage

// feedbackFlagsUsage names the flags of the four commands that store one
// record. The usage text of loom and of loom feedback both end with it.
const feedbackFlagsUsage = `  flags of comment, rate, correct and accept: --quote --prefix --suffix
    --item --field --scope --reason --repeats. Put -- before a text or a
    rating that starts with a dash`

// feedback runs the commands that store and list feedback records.
func feedback(store *kernel.SQLite, args []string, out io.Writer) error {
	if len(args) == 0 {
		return errors.New(feedbackUsage)
	}
	cmd, rest := args[0], args[1:]
	switch cmd {
	case "comment", "rate", "correct", "accept":
		return feedbackOne(store, cmd, rest, out)
	case "list":
		return feedbackList(store, rest, out)
	case "import":
		return feedbackImport(store, rest, out)
	case "fields":
		return feedbackFields(store, rest, out)
	}
	return fmt.Errorf("unknown feedback command %q\n%s", cmd, feedbackUsage)
}

// feedbackRun is a run with what a record needs from it: its topology and
// the artifacts that its steps delivered.
type feedbackRun struct {
	run       kernel.Run
	delivered []deliveredArtifact
	artifacts kernel.Artifacts
}

type deliveredArtifact struct {
	ref  kernel.ArtifactRef
	step string
}

// loadFeedbackRun reads the run, its topology as it started, and the
// artifacts of its step end records, oldest first.
func loadFeedbackRun(store *kernel.SQLite, id string) (feedbackRun, error) {
	r, ok, err := store.Get(id)
	if err != nil {
		return feedbackRun{}, err
	}
	if !ok {
		return feedbackRun{}, fmt.Errorf("run %s: not found", id)
	}
	entries, err := store.Journal(id)
	if err != nil {
		return feedbackRun{}, err
	}
	fr := feedbackRun{run: r, artifacts: kernel.Artifacts{Dir: filepath.Join(env("LOOM_HOME", ".loom"), "artifacts")}}
	for _, e := range entries {
		if e.Event != kernel.EventStepEnd {
			continue
		}
		var body struct {
			Artifacts []kernel.ArtifactRef `json:"artifacts"`
		}
		if err := json.Unmarshal(e.Body, &body); err != nil {
			return feedbackRun{}, fmt.Errorf("journal %d: %w", e.Seq, err)
		}
		for _, a := range body.Artifacts {
			fr.delivered = append(fr.delivered, deliveredArtifact{ref: a, step: e.Step})
		}
	}
	return fr, nil
}

// find resolves an artifact by its name in the run, or by a sha256: digest.
// The latest delivery wins when a step ran more than once.
func (fr feedbackRun) find(ref string) (deliveredArtifact, error) {
	digest, byDigest := strings.CutPrefix(ref, "sha256:")
	for i := len(fr.delivered) - 1; i >= 0; i-- {
		d := fr.delivered[i]
		if (byDigest && d.ref.Digest == digest) || (!byDigest && d.ref.Name == ref) {
			return d, nil
		}
	}
	return deliveredArtifact{}, fmt.Errorf("run %s: no step delivered an artifact %q", fr.run.ID, ref)
}

// artifactName returns the name in the run of the artifact that a stored
// row targets, by its digest and its step. A row whose artifact the run's
// journal does not name gives the digest.
func (fr feedbackRun) artifactName(r kernel.FeedbackRow) string {
	name := r.Digest
	for _, d := range fr.delivered {
		if d.ref.Digest == r.Digest && d.step == r.Step {
			name = d.ref.Name
		}
	}
	return name
}

// row checks one record against the topology that the run started with and
// returns the row to store. The name in the record's target is a name or a
// digest of the run's artifacts. Of the records on a gate, only a comment
// is stored here: an answer is given with loom answer. The record comes
// from the command line, so a target whose list of methods does not hold
// the command line refuses it. A record that holds the mark failed is
// refused, because only the kernel sets it.
func (fr feedbackRun) row(rec kernel.FeedbackRecord) (kernel.FeedbackRow, error) {
	return fr.checkedRow(rec, false)
}

// checkedRow is row. A record that came from the command line is refused
// by a target whose list of methods does not hold the command line. A
// record that a page hands in at a gate came through the gate's page, so
// the methods of its artifact do not apply, and it gets the record check
// for a page: a quote that is not found exactly once gives the mark.
func (fr feedbackRun) checkedRow(rec kernel.FeedbackRecord, fromPage bool) (kernel.FeedbackRow, error) {
	commandLine := !fromPage
	if rec.Kind == kernel.FeedbackAnswer {
		return kernel.FeedbackRow{}, errors.New("feedback record: an answer is given with loom answer")
	}
	row := kernel.FeedbackRow{
		Run: fr.run.ID, Kind: rec.Kind, Scope: rec.Scope, Value: rec.Value,
		Reason: rec.Reason, Repeats: rec.Repeats, Author: rec.Author,
	}
	if rec.Target.Run != "" && rec.Target.Run != fr.run.ID {
		return row, fmt.Errorf("feedback record: target names run %s, not run %s", rec.Target.Run, fr.run.ID)
	}
	var content []byte
	if rec.Target.Artifact != "" {
		d, err := fr.find(rec.Target.Artifact)
		if err != nil {
			return row, err
		}
		if content, err = os.ReadFile(fr.artifacts.Path(d.ref.Digest)); err != nil {
			return row, fmt.Errorf("artifact %s: %w", d.ref.Name, err)
		}
		rec.Target.Artifact = d.ref.Name
		row.Digest, row.Step = d.ref.Digest, d.step
		methods := fr.run.Topology.Feedback.Artifacts[d.ref.Name].Methods
		if commandLine && !kernel.AllowsMethod(methods, kernel.MethodCommand) {
			return row, fmt.Errorf("artifact %s does not allow the command line (methods: %s)",
				d.ref.Name, strings.Join(kernel.MethodKinds(methods), ", "))
		}
	} else {
		// A record on a gate names the gate's step and no digest, so
		// that loom feedback list prints it as gate <step>.
		row.Step = rec.Target.Step
		if step, ok := fr.run.Topology.Step(rec.Target.Step); commandLine && ok && step.Kind == kernel.KindGate &&
			!kernel.AllowsMethod(step.Methods, kernel.MethodCommand) {
			return row, fmt.Errorf("gate %s does not allow the command line (methods: %s)",
				step.ID, strings.Join(kernel.MethodKinds(step.Methods), ", "))
		}
	}
	if fromPage {
		checked, err := kernel.CheckPageRecord(fr.run.Topology, content, rec)
		if err != nil {
			return row, err
		}
		row.Failed = checked.Failed
	} else if err := kernel.CheckRecord(fr.run.Topology, content, rec); err != nil {
		return row, err
	}
	if len(rec.Value) > 0 {
		var compact bytes.Buffer
		if err := json.Compact(&compact, rec.Value); err != nil {
			return row, err
		}
		row.Value = compact.Bytes()
	}
	if rec.Target.Selector != nil {
		sel, err := marshalPlain(rec.Target.Selector)
		if err != nil {
			return row, err
		}
		row.Selector = sel
	}
	return row, nil
}

// marshalPlain encodes v as JSON without HTML escaping, so that <, > and &
// stay as the person typed them.
func marshalPlain(v any) ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		return nil, err
	}
	return bytes.TrimRight(buf.Bytes(), "\n"), nil
}

func textValue(s string) json.RawMessage {
	b, _ := marshalPlain(s)
	return b
}

// feedbackOne stores one record from the command line.
func feedbackOne(store *kernel.SQLite, cmd string, args []string, out io.Writer) error {
	fs := flag.NewFlagSet("feedback "+cmd, flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	var sel kernel.Selector
	var scope, reason, repeats string
	fs.StringVar(&sel.Quote, "quote", "", "")
	fs.StringVar(&sel.Prefix, "prefix", "", "")
	fs.StringVar(&sel.Suffix, "suffix", "", "")
	fs.StringVar(&sel.Item, "item", "", "")
	fs.StringVar(&sel.Field, "field", "", "")
	fs.StringVar(&scope, "scope", "", "")
	fs.StringVar(&reason, "reason", "", "")
	fs.StringVar(&repeats, "repeats", "", "")
	pos, err := parseInterspersed(fs, args)
	if err != nil {
		return fmt.Errorf("feedback %s: %w\n%s", cmd, err, feedbackUsage)
	}
	want := map[string]int{"comment": 3, "rate": 4, "correct": 3, "accept": 2}[cmd]
	if len(pos) != want {
		return fmt.Errorf("feedback %s: wrong number of arguments\n%s", cmd, feedbackUsage)
	}
	rec := kernel.FeedbackRecord{
		Target: kernel.Target{Artifact: pos[1]}, Kind: map[string]string{
			"comment": kernel.FeedbackComment, "rate": kernel.FeedbackRating,
			"correct": kernel.FeedbackCorrection, "accept": kernel.FeedbackAccept}[cmd],
		Scope: scope, Reason: reason, Repeats: repeats, Author: kernel.Author{Kind: kernel.AuthorPerson},
	}
	if sel != (kernel.Selector{}) {
		rec.Target.Selector = &sel
	}
	switch cmd {
	case "comment", "correct":
		rec.Value = textValue(pos[2])
	case "rate":
		var v any = pos[3]
		if n, err := strconv.Atoi(pos[3]); err == nil {
			v = n
		}
		if rec.Value, err = marshalPlain(map[string]any{"rating": pos[2], "value": v}); err != nil {
			return err
		}
	}
	fr, err := loadFeedbackRun(store, pos[0])
	if err != nil {
		return err
	}
	row, err := fr.row(rec)
	if err != nil {
		return err
	}
	ids, err := store.AddFeedback([]kernel.FeedbackRow{row})
	var refused *kernel.RefusedRow
	if errors.As(err, &refused) {
		return fmt.Errorf("feedback record: %w", refused.Err)
	}
	if err != nil {
		return err
	}
	fmt.Fprintln(out, ids[0])
	return nil
}

// parseInterspersed parses flags that may come after the positional arguments.
// An argument that is not a flag of the set is positional, so a text or a
// rating value may start with a dash. An argument "--" makes every argument
// after it positional.
func parseInterspersed(fs *flag.FlagSet, args []string) ([]string, error) {
	var pos []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		if a == "--" {
			return append(pos, args[i+1:]...), nil
		}
		name, _, hasValue := strings.Cut(strings.TrimLeft(a, "-"), "=")
		if !strings.HasPrefix(a, "-") || fs.Lookup(name) == nil {
			pos = append(pos, a)
			continue
		}
		n := 1
		if !hasValue && i+1 < len(args) {
			n = 2
		}
		if err := fs.Parse(args[i : i+n]); err != nil {
			return nil, err
		}
		i += n - 1
	}
	return pos, nil
}

// feedbackImport stores every record of a file, or none.
func feedbackImport(store *kernel.SQLite, args []string, out io.Writer) error {
	if len(args) != 2 {
		return fmt.Errorf("feedback import: wrong number of arguments\n%s", feedbackUsage)
	}
	_, rows, err := loadRecordFile(store, args[0], args[1], "feedback import")
	if err != nil {
		return err
	}
	ids, err := store.AddFeedback(rows)
	if err != nil {
		return err
	}
	for _, id := range ids {
		fmt.Fprintln(out, id)
	}
	return nil
}

// feedbackList prints one line for each record of a run, in the order of
// storing. A marked record ends with failed= and the reason of its mark.
func feedbackList(store *kernel.SQLite, args []string, out io.Writer) error {
	if len(args) != 1 {
		return fmt.Errorf("feedback list: wrong number of arguments\n%s", feedbackUsage)
	}
	fr, err := loadFeedbackRun(store, args[0])
	if err != nil {
		return err
	}
	rows, err := store.Feedback(args[0])
	if err != nil {
		return err
	}
	if len(rows) == 0 {
		fmt.Fprintf(out, "run %s has no feedback\n", args[0])
		return nil
	}
	for _, r := range rows {
		target := "gate " + r.Step
		if r.Digest != "" {
			target = fmt.Sprintf("%s (step %s, sha256:%s)", fr.artifactName(r), r.Step, r.Digest)
		}
		fmt.Fprintf(out, "%s  %s  %s  %s  by %s", r.ID, r.Time, r.Kind, target, r.Author.Kind)
		if r.Scope != "" {
			fmt.Fprintf(out, "  scope=%s", r.Scope)
		}
		if len(r.Selector) > 0 && string(r.Selector) != "null" {
			fmt.Fprintf(out, "  selector=%s", r.Selector)
		}
		if len(r.Value) > 0 && string(r.Value) != "null" {
			fmt.Fprintf(out, "  value=%s", r.Value)
		}
		if r.Reason != "" {
			fmt.Fprintf(out, "  reason=%q", r.Reason)
		}
		if r.Repeats != "" {
			fmt.Fprintf(out, "  repeats=%s", r.Repeats)
		}
		if r.Failed != "" {
			fmt.Fprintf(out, "  failed=%q", r.Failed)
		}
		fmt.Fprintln(out)
	}
	return nil
}

// loadRecordFile reads a file of records and checks each one against the
// topology of the run. It returns the rows to store. A refusal names the
// record, counted from 1. The prefix starts the errors about the file.
func loadRecordFile(store *kernel.SQLite, runID, path, prefix string) (feedbackRun, []kernel.FeedbackRow, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return feedbackRun{}, nil, err
	}
	var file struct {
		Records []json.RawMessage `json:"records"`
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&file); err != nil {
		return feedbackRun{}, nil, fmt.Errorf("%s: %s is not a file of records: %w", prefix, path, err)
	}
	if _, err := dec.Token(); err != io.EOF {
		return feedbackRun{}, nil, fmt.Errorf("%s: %s is not a file of records: text follows the first JSON value", prefix, path)
	}
	if len(file.Records) == 0 {
		return feedbackRun{}, nil, fmt.Errorf(`%s: %s holds no list of records, as {"records": [...]}`, prefix, path)
	}
	fr, err := loadFeedbackRun(store, runID)
	if err != nil {
		return feedbackRun{}, nil, err
	}
	rows := make([]kernel.FeedbackRow, 0, len(file.Records))
	for i, raw := range file.Records {
		var rec kernel.FeedbackRecord
		dec := json.NewDecoder(bytes.NewReader(raw))
		dec.DisallowUnknownFields()
		if err := dec.Decode(&rec); err != nil {
			return fr, nil, fmt.Errorf("record %d: %w", i+1, err)
		}
		row, err := fr.row(rec)
		if err != nil {
			return fr, nil, fmt.Errorf("record %d: %w", i+1, err)
		}
		rows = append(rows, row)
	}
	return fr, rows, nil
}
