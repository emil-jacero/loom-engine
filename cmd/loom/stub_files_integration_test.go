//go:build integration

package main

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// A file that is no text, on a real engine: a step hands over a picture, and
// the next one reads it beside a PDF that the run started on.
func TestStubFilesHandsAPictureFromStepToStep(t *testing.T) {
	stubManifestEnv(t)
	paper := filepath.Join(t.TempDir(), "paper.pdf")
	if err := os.WriteFile(paper, []byte("%PDF-1.4\n\x00\xff\xfe"), 0o600); err != nil {
		t.Fatal(err)
	}
	loom(t, "artifact", "add", "paper", paper, "-m", "A paper.")
	id := strings.TrimSpace(loom(t, "start", "stub-files", "draw a chart", "--memory", "paper=paper"))
	loom(t, "serve", "--drain")
	status := loom(t, "status", id)
	if !strings.Contains(status, "status    delivered") {
		t.Fatalf("the run is not delivered:\n%s", status)
	}
	last := status[strings.Index(status, "last step look ended as done"):]
	for name, content := range map[string]string{"chart.png": loom(t, "artifact", "show", id+"/chart.png"), "paper": loom(t, "artifact", "show", "paper")} {
		saw := regexp.MustCompile(`"` + name + `": \{\s*"sha256": "([0-9a-f]+)"`).FindStringSubmatch(last)
		if saw == nil || saw[1] != digestOf(content) {
			t.Errorf("the step saw %v for %s, want the digest %s of what Loom gives back", saw, name, digestOf(content))
		}
	}
	if chart := loom(t, "artifact", "show", id+"/chart.png"); !strings.HasPrefix(chart, "\x89PNG") {
		t.Errorf("the chart starts with %q and is no PNG", chart[:min(8, len(chart))])
	}
}
