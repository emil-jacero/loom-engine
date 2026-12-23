package kernel

import (
	"bytes"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

// Dagger gives every command in a container a token for its own API, unless
// the call that runs the command turns that off. With the token a command can
// start containers and have the engine read for it. The code of a module
// needs the API. A command does not, and a model may have chosen it. Dagger
// has no setting for all commands, so Loom reads the source of each step
// module, and of the modules that it calls, and refuses a call that leaves
// the API on. It does not have the source of a module that is not on this
// computer, so that one is not checked.

// commandCalls are the calls of Dagger's API that run a command, and the
// argument that turns the API off, by the ending of the source file.
var commandCalls = map[string]language{
	".py": {call: regexp.MustCompile(`\.\s*(with_exec|as_service|up|terminal|with_default_terminal_cmd)\s*\(`), off: regexp.MustCompile(`\bdisable_dagger_in_dagger\s*=\s*True\b`),
		comments: map[string]string{"#": "\n"}, quotes: []string{`"""`, `'''`, `"`, `'`}, filled: regexp.MustCompile(`(?i)\b(f|fr|rf|t|tr|rt)["']+$`)},
	".go": {call: regexp.MustCompile(`\.\s*(WithExec|AsService|Up|Terminal|WithDefaultTerminalCmd)\s*\(`), off: regexp.MustCompile(`\bDisableDaggerInDagger\s*:\s*true\b`),
		comments: map[string]string{"//": "\n", "/*": "*/"}, quotes: []string{`"`, `'`, "`"}},
	".ts": {call: regexp.MustCompile(`\.\s*(withExec|asService|up|terminal|withDefaultTerminalCmd)\s*\(`), off: regexp.MustCompile(`\bdisableDaggerInDagger\s*:\s*true\b`),
		comments: map[string]string{"//": "\n", "/*": "*/"}, quotes: []string{`"`, `'`, "`"}, filled: regexp.MustCompile("`$")},
}

// language is what the check knows of the language of a source file.
type language struct {
	call, off *regexp.Regexp
	comments  map[string]string // how a comment begins, and how it ends
	quotes    []string          // around a text, the longer ones first
	// filled matches the beginning of a text that has code in it, such as
	// f"{a}". With none, no text has.
	filled *regexp.Regexp
}

func init() {
	for _, ending := range []string{".tsx", ".mts", ".js", ".mjs"} {
		commandCalls[ending] = commandCalls[".ts"]
	}
}

// notSource are the folders of a module that Dagger generates, and its tests.
var notSource = []string{"sdk", "clients", "tests", filepath.Join("internal", "dagger"), "node_modules", "__pycache__"}

// checkStepCommands checks the module of a step, and every module that it
// calls whose source is here.
func checkStepCommands(step, module string) error {
	modules, err := modulesOf(module)
	if err != nil {
		return fmt.Errorf("workflow: step %q: %w", step, err)
	}
	for _, m := range modules {
		if IsRemoteModuleRef(m) {
			continue
		}
		if err := checkCommands(step, m); err != nil {
			return err
		}
	}
	return nil
}

// checkCommands refuses a step module with a command that can call Dagger's
// own API. It reads the source as text, so it is a guard against a slip of
// the author, and not against an author who hides a call.
func checkCommands(step, module string) error {
	return filepath.WalkDir(module, func(path string, e fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if e.IsDir() {
			under, err := filepath.Rel(module, path)
			if err == nil && under != "." && (strings.HasPrefix(e.Name(), ".") || slices.Contains(notSource, under)) {
				return filepath.SkipDir
			}
			return err
		}
		rule, ok := commandCalls[filepath.Ext(path)]
		if !ok {
			return nil
		}
		if info, err := os.Stat(path); err != nil || !info.Mode().IsRegular() { // a link counts as what it leads to
			return err
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		source := rule.code(raw)
		for _, at := range rule.call.FindAllIndex(source, -1) {
			if rule.off.Match(ownArguments(source, at[1])) {
				continue
			}
			line := 1 + strings.Count(string(source[:at[0]]), "\n")
			return fmt.Errorf("workflow: step %q: %s:%d runs a command that can call Dagger's own API, and so get round the closed network. Turn the API off in that call, in Python with disable_dagger_in_dagger=True", step, path, line)
		}
		return nil
	})
}

// code returns the source with a space for each letter of a comment and of a
// text, so that only code is left, at the same places. In a text that has
// code in it, the calls that run a command stay, and nothing else: there the
// check does not find the arguments, so it refuses the call.
func (l language) code(source []byte) []byte {
	code := slices.Clone(source)
	blank := func(from, to int, keep *regexp.Regexp) {
		var kept [][]int
		if keep != nil {
			kept = keep.FindAllIndex(source[from:to], -1)
		}
		for i := from; i < to; i++ {
			in := func(at []int) bool { return from+at[0] <= i && i < from+at[1] }
			if code[i] != '\n' && !slices.ContainsFunc(kept, in) {
				code[i] = ' '
			}
		}
	}
next:
	for i := 0; i < len(source); {
		for begin, end := range l.comments {
			if bytes.HasPrefix(source[i:], []byte(begin)) {
				to := len(source)
				if n := bytes.Index(source[i+len(begin):], []byte(end)); n >= 0 {
					to = i + len(begin) + n + len(end)
				}
				blank(i, to, nil)
				i = to
				continue next
			}
		}
		for _, quote := range l.quotes {
			if !bytes.HasPrefix(source[i:], []byte(quote)) {
				continue
			}
			to := i + len(quote)
			for to < len(source) && !bytes.HasPrefix(source[to:], []byte(quote)) {
				if source[to] == '\\' && !(quote == "`" && l.filled == nil) { // a raw text of Go has no escapes
					to++
				}
				to++
			}
			// Only the long quotes go over the end of a line. A single one that
			// does is no quote, such as one in a regular expression.
			if end := bytes.IndexByte(source[i:], '\n'); len(quote) == 1 && quote != "`" && end >= 0 && to > i+end && !bytes.Contains(source[i:to], []byte("\\\n")) {
				i += end
				continue next
			}
			to = min(to+len(quote), len(source))
			var keep *regexp.Regexp
			if l.filled != nil && l.filled.Match(source[max(0, i-3):i+len(quote)]) {
				keep = l.call
			}
			blank(i, to, keep)
			i = to
			continue next
		}
		i++
	}
	return code
}

// ownArguments returns what stands between the brackets of a call, without
// what stands in the brackets of another call inside it.
func ownArguments(code []byte, start int) []byte {
	var own []byte
	open := 1
	for _, c := range code[start:] {
		switch c {
		case '(':
			open++
		case ')':
			if open--; open == 0 {
				return own
			}
		}
		if open == 1 {
			own = append(own, c)
		}
	}
	return nil // no bracket closes it, so nothing is known of it
}
