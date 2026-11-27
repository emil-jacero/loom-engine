package kernel

import (
	"strings"
	"testing"
)

// The tests of the mark (design.md, A18) run the record check for a record
// that a page hands in. The artifact is reportText of feedback_test.go: it
// holds "beta" twice, "gamma" once and "omega" not at all.

func checkedFromPage(t *testing.T, rec string) FeedbackRecord {
	t.Helper()
	got, err := CheckPageRecord(topology(t, feedbackToy), []byte(reportText), feedbackRecord(t, rec))
	if err != nil {
		t.Fatalf("refused %s: %v", rec, err)
	}
	return got
}

func keepsQuote(t *testing.T, got FeedbackRecord, quote string) {
	t.Helper()
	if got.Target.Artifact != "report.md" || got.Target.Selector == nil || got.Target.Selector.Quote != quote {
		t.Errorf("the record kept the target %+v, want report.md with the quote %q", got.Target, quote)
	}
}

// Scenario: A page comment whose quote is not in the artifact is kept and marked.
func TestCheckPageRecordKeepsAndMarksAQuoteThatIsNotInTheArtifact(t *testing.T) {
	got := checkedFromPage(t, `{"target":{"artifact":"report.md","selector":{"quote":"omega"}},"kind":"comment","value":"x",`+person+`}`)
	keepsQuote(t, got, "omega")
	if !strings.Contains(got.Failed, "not in the artifact") {
		t.Errorf("the mark is %q, want a reason that says the quote is not in the artifact", got.Failed)
	}
}

// Scenario: A page comment whose quote matches more than once is kept and marked.
func TestCheckPageRecordKeepsAndMarksAQuoteThatMatchesMoreThanOnce(t *testing.T) {
	got := checkedFromPage(t, `{"target":{"artifact":"report.md","selector":{"quote":"beta"}},"kind":"comment","value":"x",`+person+`}`)
	keepsQuote(t, got, "beta")
	if !strings.Contains(got.Failed, "more than once") {
		t.Errorf("the mark is %q, want a reason that says the quote matches more than once", got.Failed)
	}
}

// Requirement: A marked record shows its mark. Only a quote that is not
// found exactly once gives the mark, so a page comment on a quote that is
// in the artifact once has none.
func TestCheckPageRecordGivesNoMarkToAQuoteThatIsThereOnce(t *testing.T) {
	got := checkedFromPage(t, `{"target":{"artifact":"report.md","selector":{"quote":"gamma"}},"kind":"comment","value":"x",`+person+`}`)
	keepsQuote(t, got, "gamma")
	if got.Failed != "" {
		t.Errorf("a quote that is in the artifact once got the mark %q", got.Failed)
	}
}
