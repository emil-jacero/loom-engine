package kernel

import (
	"strings"
	"testing"
)

func TestParseEnvelope(t *testing.T) {
	valid := []string{
		`{"outcome": "done", "output": {"angles": []}}`,
		`{"outcome": "limit", "error": "out of turns"}`,
		`{"outcome": "invalid", "output": null, "error": "the plan failed its check twice"}`,
	}
	for _, src := range valid {
		if _, err := ParseEnvelope([]byte(src)); err != nil {
			t.Errorf("%s: %v", src, err)
		}
	}

	bad := map[string]string{
		"no JSON":                 `Traceback (most recent call last):`,
		"an empty reply":          ``,
		"two values":              `{"outcome": "limit"} {"outcome": "limit"}`,
		"an unknown outcome":      `{"outcome": "success", "output": {}}`,
		"no outcome":              `{"output": {}}`,
		"done without an output":  `{"outcome": "done"}`,
		"done with a null output": `{"outcome": "done", "output": null}`,
	}
	for name, src := range bad {
		if _, err := ParseEnvelope([]byte(src)); err == nil {
			t.Errorf("%s: accepted %s", name, src)
		}
	}
}

// Scenario: An artifact with no why fails the launch. The reason names the
// artifact and the field why. No command prints the reason of a failed
// launch, so this is tested here.
func TestParseEnvelopeRefusesAnArtifactWithNoWhy(t *testing.T) {
	for name, src := range map[string]string{
		"no why": `{"outcome": "done", "output": {}, "artifacts": [
			{"name": "plan.md", "media_type": "text/markdown", "content": "# Plan\n"}]}`,
		"a why of spaces": `{"outcome": "done", "output": {}, "artifacts": [
			{"name": "plan.md", "media_type": "text/markdown", "content": "# Plan\n", "why": "   "}]}`,
	} {
		_, err := ParseEnvelope([]byte(src))
		if err == nil {
			t.Errorf("%s: accepted %s", name, src)
			continue
		}
		if !strings.Contains(err.Error(), "plan.md") || !strings.Contains(err.Error(), "why") {
			t.Errorf("%s: the reason does not name plan.md and the field why: %v", name, err)
		}
	}
}
