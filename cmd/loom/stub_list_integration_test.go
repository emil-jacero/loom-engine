//go:build integration

package main

import (
	"regexp"
	"strings"
	"testing"
)

// innerLine reads a line of loom status that names an inner run.
var innerLine = regexp.MustCompile(`(?m)^inner +score (\d+) \([^)]*\): (r-[0-9a-f]+), (\w+) at (\w+)$`)

// The two kinds of step without a model, on a real engine: stub-list starts
// stub-item for each line of its question, and the programs of both run.
func TestStubListRunsAWorkflowForEachItem(t *testing.T) {
	stubManifestEnv(t)
	id := strings.TrimSpace(loom(t, "start", "stub-list", "CVE 5\nCVE 9\nCVE 7"))
	loom(t, "serve", "--drain")
	status := loom(t, "status", id)
	if n := len(innerLine.FindAllString(status, -1)); n != 2 || !strings.Contains(status, "score 3 (CVE 7): not started yet") {
		t.Fatalf("want two inner runs at their gates and a third that waits for its start:\n%s", status)
	}
	for range 2 {
		for _, m := range innerLine.FindAllStringSubmatch(loom(t, "status", id), -1) {
			if m[3] == "waiting" {
				loom(t, "answer", m[2], "approve")
			}
		}
		loom(t, "serve", "--drain")
	}
	status = loom(t, "status", id)
	if !strings.Contains(status, "status    delivered") {
		t.Fatalf("the run is not delivered:\n%s", status)
	}
	last := status[strings.Index(status, "last step sort ended as done"):]
	nine, seven, five := strings.Index(last, `"CVE 9"`), strings.Index(last, `"CVE 7"`), strings.Index(last, `"CVE 5"`)
	if five < 0 || !(nine < seven && seven < five) {
		t.Errorf("the scores are not in order, the highest first:\n%s", last)
	}
}
