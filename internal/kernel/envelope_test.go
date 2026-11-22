package kernel

import "testing"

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
