package view_test

import (
	"net/http"
	"regexp"
	"sort"
	"strings"
	"testing"
)

// The test of the page script as the viewer serves it (run-actions, fix
// round 2 after verify, finding F53; docs/test-strategy.md: the page has no
// browser test). index.html loads each script as <script type="module">,
// and a browser refuses the whole of a module script that declares one
// top-level name twice, so the viewer shows nothing. The test reads each
// module script that index.html names through the viewer's own handler, and
// finds the top-level declarations by their start at the first column of a
// line.

// moduleScript finds the src of each <script type="module" src="..."> of
// index.html.
var moduleScript = regexp.MustCompile(`<script\s+type="module"\s+src="([^"]+)"`)

// topLevelName finds a declaration at the start of a line: function NAME(,
// async function NAME(, const NAME, let NAME or class NAME, each also after
// export.
var topLevelName = regexp.MustCompile(`(?m)^(?:export\s+)?(?:async\s+function\s*\*?\s*|function\s*\*?\s*|const\s+|let\s+|class\s+)([A-Za-z_$][\w$]*)`)

func TestThePageScriptDeclaresEachTopLevelNameOnce(t *testing.T) {
	// Scenario: F53, the page script is loaded as a module, so the browser refuses it whole when a top-level name is declared twice
	// Fails when: a module script that index.html loads declares one top-level name (a function, async function, const, let or class at the start of a line) more than once, as the two drawEnd of the workflow drawing and of Start again
	h := viewer(t, emptyStore(t))
	status, index := fetch(t, h, "/")
	if status != http.StatusOK {
		t.Fatalf("GET /: status %d, want 200", status)
	}
	srcs := moduleScript.FindAllStringSubmatch(string(index), -1)
	if len(srcs) == 0 {
		t.Fatalf("index.html loads no <script type=\"module\" src=...>:\n%s", index)
	}
	for _, src := range srcs {
		path := "/" + strings.TrimPrefix(src[1], "/")
		status, script := fetch(t, h, path)
		if status != http.StatusOK {
			t.Fatalf("GET %s: status %d, want 200", path, status)
		}
		lines := map[string][]int{}
		text := string(script)
		for _, m := range topLevelName.FindAllStringSubmatchIndex(text, -1) {
			name := text[m[2]:m[3]]
			lines[name] = append(lines[name], strings.Count(text[:m[0]], "\n")+1)
		}
		var twice []string
		for name, at := range lines {
			if len(at) > 1 {
				twice = append(twice, name)
			}
		}
		sort.Strings(twice)
		for _, name := range twice {
			t.Errorf("%s declares the top-level name %s %d times, at lines %v, want once: a browser refuses the whole module script", path, name, len(lines[name]), lines[name])
		}
	}
}
