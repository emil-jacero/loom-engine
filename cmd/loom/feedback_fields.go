package main

import (
	"fmt"
	"io"
	"maps"
	"slices"
	"strings"

	"github.com/emil-jacero/loom-engine/internal/kernel"
)

// feedbackFields prints the feedback fields that the topology of a run
// declares: its scopes, then each artifact with its methods, its ratings
// and its correctable item fields. It prints in sorted order. An artifact
// with no list of methods prints none.
func feedbackFields(store *kernel.SQLite, args []string, out io.Writer) error {
	if len(args) != 1 {
		return fmt.Errorf("feedback fields: wrong number of arguments\n%s", feedbackUsage)
	}
	fr, err := loadFeedbackRun(store, args[0])
	if err != nil {
		return err
	}
	fb := fr.run.Topology.Feedback
	if len(fb.Scopes) == 0 && len(fb.Artifacts) == 0 {
		fmt.Fprintf(out, "run %s: the workflow declares no feedback fields\n", args[0])
		return nil
	}
	if len(fb.Scopes) > 0 {
		fmt.Fprintln(out, "scopes:")
		for _, name := range slices.Sorted(maps.Keys(fb.Scopes)) {
			fmt.Fprintf(out, "  %s: %s\n", name, fb.Scopes[name])
		}
	}
	for _, art := range slices.Sorted(maps.Keys(fb.Artifacts)) {
		a := fb.Artifacts[art]
		fmt.Fprintf(out, "artifact %s\n", art)
		if a.Methods != nil {
			fmt.Fprintf(out, "  methods: %s\n", strings.Join(kernel.MethodKinds(a.Methods), ", "))
		}
		for _, name := range slices.Sorted(maps.Keys(a.Ratings)) {
			r := a.Ratings[name]
			if r.Thumbs {
				fmt.Fprintf(out, "  rating %s: thumbs\n", name)
			} else {
				fmt.Fprintf(out, "  rating %s: scale %d to %d, pass mark %d\n", name, r.Scale[0], r.Scale[1], r.Pass)
			}
		}
		if it := a.Items; it.Path != "" || it.Key != "" || len(it.Fields) > 0 {
			fmt.Fprintf(out, "  items at %s, named by %s\n", a.Items.Path, a.Items.Key)
			for _, f := range slices.Sorted(maps.Keys(a.Items.Fields)) {
				fmt.Fprintf(out, "    field %s: %v\n", f, a.Items.Fields[f])
			}
		}
	}
	return nil
}
