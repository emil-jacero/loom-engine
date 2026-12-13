package kernel

import (
	"encoding/json"
	"strings"
	"testing"
)

const feedbackToy = `{"schema":"loom.workflow/v1","name":"toy","entry":"write",
"steps":{"write":{"kind":"agent","module":"./modules/f","on":{"done":"plan"}},"plan":{"kind":"gate","answers":["approve"],"on":{"approve":"deliver"}}},
"feedback":{"scopes":{"sources":"Which sources.","style":"How it is written.","coverage":"What it covers."},
"artifacts":{"report.md":{"ratings":{"overall":{"scale":[1,5],"pass":4},"useful":"thumbs"}},
"data.json":{"items":{"path":"advisories","key":"id","fields":{"severity":["LOW","MEDIUM","HIGH","CRITICAL"]}}}}}}`

const reportText = "alpha beta gamma beta delta"
const dataJSON = `{"advisories":[{"id":"CVE-2026-1234","severity":"HIGH","vendor":"x"}]}`

func feedbackRecord(t *testing.T, src string) FeedbackRecord {
	t.Helper()
	var r FeedbackRecord
	if err := json.Unmarshal([]byte(src), &r); err != nil {
		t.Fatalf("bad test record: %v", err)
	}
	return r
}

const person = `"author":{"kind":"person"}`

func accepted(t *testing.T, artifact, rec string) {
	t.Helper()
	if err := CheckRecord(topology(t, feedbackToy), []byte(artifact), feedbackRecord(t, rec)); err != nil {
		t.Errorf("refused %s: %v", rec, err)
	}
}

func refusedWith(t *testing.T, artifact, rec string, parts ...string) {
	t.Helper()
	err := CheckRecord(topology(t, feedbackToy), []byte(artifact), feedbackRecord(t, rec))
	if err == nil {
		t.Fatalf("accepted %s", rec)
	}
	if strings.Contains(err.Error(), "not implemented") {
		t.Errorf("error %q is the stub's, not a reason", err)
	}
	for _, p := range parts {
		if !strings.Contains(err.Error(), p) {
			t.Errorf("error %q does not name %q", err, p)
		}
	}
}

func TestCheckRecordAcceptsACommentOnAQuoteThatIsThereOnce(t *testing.T) {
	accepted(t, reportText, `{"target":{"artifact":"report.md","selector":{"quote":"gamma"}},"kind":"comment","value":"x",`+person+`}`)
}

func TestCheckRecordRefusesAQuoteThatIsNotInTheArtifact(t *testing.T) {
	refusedWith(t, reportText, `{"target":{"artifact":"report.md","selector":{"quote":"omega"}},"kind":"comment","value":"x",`+person+`}`, "not in the artifact")
}

func TestCheckRecordRefusesAQuoteThatMatchesMoreThanOnce(t *testing.T) {
	refusedWith(t, reportText, `{"target":{"artifact":"report.md","selector":{"quote":"beta"}},"kind":"comment","value":"x",`+person+`}`, "more than once")
}

func TestCheckRecordTakesTextBeforeTheQuoteToPickOneMatch(t *testing.T) {
	accepted(t, reportText, `{"target":{"artifact":"report.md","selector":{"quote":"beta","prefix":"alpha "}},"kind":"comment","value":"x",`+person+`}`)
}

func TestCheckRecordAcceptsACommentOnTheWholeArtifact(t *testing.T) {
	accepted(t, reportText, `{"target":{"artifact":"report.md"},"kind":"comment","value":"x",`+person+`}`)
}

func TestCheckRecordRefusesAnUnknownItem(t *testing.T) {
	refusedWith(t, dataJSON, `{"target":{"artifact":"data.json","selector":{"item":"CVE-0000-0000","field":"severity"}},"kind":"correction","value":"LOW","reason":"r",`+person+`}`, "CVE-0000-0000")
}

// Scenario: An unknown item is refused. report.md declares no items, so
// every item is unknown there, and the reason still names it.
func TestCheckRecordRefusesAnUnknownItemOnAnArtifactWithNoItems(t *testing.T) {
	refusedWith(t, reportText, `{"target":{"artifact":"report.md","selector":{"item":"CVE-0000-0000","field":"severity"}},"kind":"comment","value":"x",`+person+`}`, "CVE-0000-0000")
}

// Scenario: A missing part comes before an undeclared field. The record
// breaks two rules: report.md declares no items, and so no field vendor.
// The reason is the one of the missing item.
func TestCheckRecordNamesTheMissingItemBeforeAnUndeclaredField(t *testing.T) {
	refusedWith(t, reportText, `{"target":{"artifact":"report.md","selector":{"item":"CVE-2026-1234","field":"vendor"}},"kind":"correction","value":"y","reason":"r",`+person+`}`, "CVE-2026-1234", "declares no items")
}

// Scenario: A comment on a gate is accepted.
func TestCheckRecordAcceptsACommentOnAGate(t *testing.T) {
	accepted(t, "", `{"target":{"run":"r-01","step":"plan"},"kind":"comment","value":"the plan misses the costs",`+person+`}`)
}

// Scenario: A rating on a gate is refused. The reason says that only an
// answer or a comment targets a gate.
func TestCheckRecordRefusesARatingOnAGate(t *testing.T) {
	refusedWith(t, "", `{"target":{"run":"r-01","step":"plan"},"kind":"rating","value":{"rating":"overall","value":5},`+person+`}`, "answer", "comment", "gate")
}

func TestCheckRecordRefusesAGateThatTheRunDoesNotHave(t *testing.T) {
	refusedWith(t, "", `{"target":{"run":"r-01","step":"write"},"kind":"answer","value":"approve",`+person+`}`, "write")
}

func TestCheckRecordRefusesAnUnknownKind(t *testing.T) {
	refusedWith(t, reportText, `{"target":{"artifact":"report.md"},"kind":"note","value":"x",`+person+`}`, "note")
}

func TestCheckRecordRefusesAnAuthorWithNoKind(t *testing.T) {
	refusedWith(t, reportText, `{"target":{"artifact":"report.md"},"kind":"comment","value":"x","author":{}}`, "author kind")
}

func TestCheckRecordRefusesAModelAuthorWithNoRun(t *testing.T) {
	refusedWith(t, reportText, `{"target":{"artifact":"report.md"},"kind":"comment","value":"x","author":{"kind":"model","role":"judge","model":"m"}}`, "run")
}

func TestCheckRecordRefusesAScopeThatTheWorkflowDoesNotDeclare(t *testing.T) {
	refusedWith(t, reportText, `{"target":{"artifact":"report.md"},"kind":"comment","scope":"tone","value":"x",`+person+`}`, "tone")
}

func TestCheckRecordAcceptsADeclaredScope(t *testing.T) {
	accepted(t, reportText, `{"target":{"artifact":"report.md"},"kind":"comment","scope":"sources","value":"x",`+person+`}`)
}

func TestCheckRecordRefusesACommentWithNoText(t *testing.T) {
	refusedWith(t, reportText, `{"target":{"artifact":"report.md"},"kind":"comment","value":"",`+person+`}`)
}

func TestCheckRecordAcceptsARatingOnItsScale(t *testing.T) {
	accepted(t, reportText, `{"target":{"artifact":"report.md"},"kind":"rating","value":{"rating":"overall","value":4},`+person+`}`)
}

func TestCheckRecordRefusesARatingOffItsScale(t *testing.T) {
	refusedWith(t, reportText, `{"target":{"artifact":"report.md"},"kind":"rating","value":{"rating":"overall","value":6},"reason":"r",`+person+`}`, "overall", "1", "5")
}

func TestCheckRecordRefusesARatingThatIsNotDeclared(t *testing.T) {
	refusedWith(t, reportText, `{"target":{"artifact":"report.md"},"kind":"rating","value":{"rating":"clarity","value":4},`+person+`}`, "clarity")
}

func TestCheckRecordAcceptsAnAcceptOnAnArtifactWithNoDeclaredFields(t *testing.T) {
	top := topology(t, research)
	rec := feedbackRecord(t, `{"target":{"artifact":"report.md"},"kind":"accept",`+person+`}`)
	if err := CheckRecord(top, []byte(reportText), rec); err != nil {
		t.Errorf("refused accept: %v", err)
	}
}

func TestCheckRecordRefusesAnAcceptOnAPartOfAnArtifact(t *testing.T) {
	refusedWith(t, reportText, `{"target":{"artifact":"report.md","selector":{"quote":"gamma"}},"kind":"accept",`+person+`}`, "whole")
}

// The reason is about the whole artifact even when the quote is not there:
// the kind refuses a part before the part is looked up.
func TestCheckRecordRefusesAnAcceptOnAQuoteThatIsNotInTheArtifact(t *testing.T) {
	refusedWith(t, reportText, `{"target":{"artifact":"report.md","selector":{"quote":"omega"}},"kind":"accept",`+person+`}`, "accept", "whole artifact")
}

func TestCheckRecordRefusesAnAcceptOnAnItemOfAnArtifactWithNoItems(t *testing.T) {
	refusedWith(t, reportText, `{"target":{"artifact":"report.md","selector":{"item":"CVE-2026-1234","field":"severity"}},"kind":"accept",`+person+`}`, "accept", "whole artifact")
}

func TestCheckRecordRefusesARatingOnAQuoteOfAnArtifact(t *testing.T) {
	refusedWith(t, reportText, `{"target":{"artifact":"report.md","selector":{"quote":"gamma"}},"kind":"rating","value":{"rating":"overall","value":4},`+person+`}`, "rating", "whole artifact")
}

func TestCheckRecordRefusesARatingOnAQuoteThatIsNotInTheArtifact(t *testing.T) {
	refusedWith(t, reportText, `{"target":{"artifact":"report.md","selector":{"quote":"omega"}},"kind":"rating","value":{"rating":"overall","value":4},`+person+`}`, "rating", "whole artifact")
}

func TestCheckRecordRefusesAnAcceptWithAValue(t *testing.T) {
	refusedWith(t, reportText, `{"target":{"artifact":"report.md"},"kind":"accept","value":"yes",`+person+`}`, "value")
}

func TestCheckRecordAcceptsAnAcceptFromAModelAuthorWithARun(t *testing.T) {
	accepted(t, reportText, `{"target":{"artifact":"report.md"},"kind":"accept","author":{"kind":"model","role":"judge","model":"m","run":"r-01"}}`)
}

func TestCheckRecordRefusesAnAcceptFromAModelAuthorWithNoRun(t *testing.T) {
	refusedWith(t, reportText, `{"target":{"artifact":"report.md"},"kind":"accept","author":{"kind":"model","role":"judge","model":"m"}}`, "run")
}

func TestCheckRecordRefusesALowRatingWithNoReason(t *testing.T) {
	refusedWith(t, reportText, `{"target":{"artifact":"report.md"},"kind":"rating","value":{"rating":"overall","value":2},`+person+`}`, "reason")
}

func TestCheckRecordAcceptsALowRatingWithAReason(t *testing.T) {
	accepted(t, reportText, `{"target":{"artifact":"report.md"},"kind":"rating","value":{"rating":"overall","value":2},"reason":"cites vendor blogs as evidence",`+person+`}`)
}

func TestCheckRecordNeedsNoReasonAtThePassMark(t *testing.T) {
	accepted(t, reportText, `{"target":{"artifact":"report.md"},"kind":"rating","value":{"rating":"overall","value":4},`+person+`}`)
}

func TestCheckRecordRefusesAThumbsDownWithNoReason(t *testing.T) {
	refusedWith(t, reportText, `{"target":{"artifact":"report.md"},"kind":"rating","value":{"rating":"useful","value":"down"},`+person+`}`, "reason")
}

func TestCheckRecordAcceptsAThumbsUpWithNoReason(t *testing.T) {
	accepted(t, reportText, `{"target":{"artifact":"report.md"},"kind":"rating","value":{"rating":"useful","value":"up"},`+person+`}`)
}

func TestCheckRecordTakesAnAllowedValueForADeclaredField(t *testing.T) {
	accepted(t, dataJSON, `{"target":{"artifact":"data.json","selector":{"item":"CVE-2026-1234","field":"severity"}},"kind":"correction","value":"MEDIUM","reason":"vendor lowered it",`+person+`}`)
}

// Scenario: A declared field takes an allowed value. The item's key is a
// JSON number, and the selector names it as the digits the artifact holds.
// A large number must still be found: the kernel refuses only a target it
// cannot find.
func TestCheckRecordFindsAnItemWhoseKeyIsALargeNumber(t *testing.T) {
	accepted(t, `{"advisories":[{"id":12345678,"severity":"HIGH"}]}`, `{"target":{"artifact":"data.json","selector":{"item":"12345678","field":"severity"}},"kind":"correction","value":"MEDIUM","reason":"vendor lowered it",`+person+`}`)
}

// Guard: an item whose key is a small JSON number is found.
func TestCheckRecordFindsAnItemWhoseKeyIsASmallNumber(t *testing.T) {
	accepted(t, `{"advisories":[{"id":42,"severity":"HIGH"}]}`, `{"target":{"artifact":"data.json","selector":{"item":"42","field":"severity"}},"kind":"correction","value":"MEDIUM","reason":"vendor lowered it",`+person+`}`)
}

func TestCheckRecordRefusesAValueThatIsNotAllowed(t *testing.T) {
	refusedWith(t, dataJSON, `{"target":{"artifact":"data.json","selector":{"item":"CVE-2026-1234","field":"severity"}},"kind":"correction","value":"SEVERE","reason":"r",`+person+`}`, "LOW", "MEDIUM", "HIGH", "CRITICAL")
}

func TestCheckRecordRefusesAFieldThatIsNotDeclared(t *testing.T) {
	refusedWith(t, dataJSON, `{"target":{"artifact":"data.json","selector":{"item":"CVE-2026-1234","field":"vendor"}},"kind":"correction","value":"y","reason":"r",`+person+`}`, "vendor")
}

func TestCheckRecordAcceptsACorrectionOfQuotedText(t *testing.T) {
	accepted(t, reportText, `{"target":{"artifact":"report.md","selector":{"quote":"gamma"}},"kind":"correction","value":"gamma ray","reason":"typo",`+person+`}`)
}
