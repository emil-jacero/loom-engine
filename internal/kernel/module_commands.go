package kernel

import (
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
// start containers and have the engine read a page for it. The code of a
// module needs the API. A command does not, and a model may have chosen it.
// Dagger has no setting for all commands, so Loom reads the source of each
// step module and refuses a call that leaves the API on.

// commandCalls are the calls of Dagger's API that run a command, and the
// argument that turns the API off, by the ending of the source file.
var commandCalls = map[string]struct{ call, off *regexp.Regexp }{
	".py": {regexp.MustCompile(`\.(with_exec|as_service|up|terminal|with_default_terminal_cmd)\(`), regexp.MustCompile(`\bdisable_dagger_in_dagger\s*=\s*True\b`)},
	".go": {regexp.MustCompile(`\.(WithExec|AsService|Up|Terminal|WithDefaultTerminalCmd)\(`), regexp.MustCompile(`\bDisableDaggerInDagger:\s*true\b`)},
	".ts": {regexp.MustCompile(`\.(withExec|asService|up|terminal|withDefaultTerminalCmd)\(`), regexp.MustCompile(`\bdisableDaggerInDagger:\s*true\b`)},
}

// notSource are the folders of a module that Dagger generates, and its tests.
var notSource = []string{"sdk", "clients", "tests", filepath.Join("internal", "dagger"), "node_modules", "__pycache__"}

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
		if !ok || !e.Type().IsRegular() {
			return nil
		}
		source, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		for _, at := range rule.call.FindAllIndex(source, -1) {
			if rule.off.Match(argumentsAt(source, at[1])) {
				continue
			}
			line := 1 + strings.Count(string(source[:at[0]]), "\n")
			return fmt.Errorf("workflow: step %q: %s:%d runs a command that can call Dagger's own API, and so get round the closed network. Turn the API off in that call, in Python with disable_dagger_in_dagger=True", step, path, line)
		}
		return nil
	})
}

// argumentsAt returns the source from the first argument of a call to the
// bracket that closes it.
func argumentsAt(source []byte, start int) []byte {
	open := 1
	var quote byte
	for i := start; i < len(source); i++ {
		c := source[i]
		switch {
		case quote != 0:
			if c == '\\' {
				i++
			} else if c == quote {
				quote = 0
			}
		case c == '"' || c == '\'' || c == '`':
			quote = c
		case c == '(' || c == '[' || c == '{':
			open++
		case c == ')' || c == ']' || c == '}':
			if open--; open == 0 {
				return source[start:i]
			}
		}
	}
	return source[start:]
}
