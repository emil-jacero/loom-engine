package kernel

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

// PinnedModule records the resolved reference and, for a local module, the
// directory digest of one module referenced by a workflow manifest.
type PinnedModule struct {
	Ref    string `json:"ref"`
	Digest string `json:"digest,omitempty"`
}

// LoadedWorkflow is a validated loom.workflow/v1 manifest with its module
// references resolved and pinned.
type LoadedWorkflow struct {
	Dir      string
	Topology Topology
	Digest   string
	Modules  map[string]PinnedModule
}

// LoadWorkflow reads, validates, resolves, and pins the workflow folder at dir:
// the module of each agent step and process step, of the page of each review gate, and of each
// annotate method of a feedback artifact.
// Local module paths resolve relative to dir and must contain dagger-module.toml.
// Remote Git references must carry an explicit @ref; OCI and unpinned remote
// references are refused.
//
// The workflow of each workflow step is loaded and checked in the same way,
// and becomes part of the topology. A workflow that contains itself is
// refused.
func LoadWorkflow(dir string) (LoadedWorkflow, error) {
	return loadWorkflow(dir, nil)
}

// outerWorkflow is a workflow that is being loaded: its folder and its name.
type outerWorkflow struct{ dir, name string }

// loadWorkflow is LoadWorkflow for a workflow inside the workflows of outer.
func loadWorkflow(dir string, outer []outerWorkflow) (LoadedWorkflow, error) {
	absDir, err := filepath.Abs(dir)
	if err != nil {
		return LoadedWorkflow{}, fmt.Errorf("workflow %s: %w", dir, err)
	}
	// Two names of one folder are one workflow.
	realDir, err := filepath.EvalSymlinks(absDir)
	if err != nil {
		realDir = absDir // the read below says what is wrong
	}

	manifestPath := filepath.Join(absDir, "workflow.json")
	manifestBytes, err := os.ReadFile(manifestPath)
	if err != nil {
		return LoadedWorkflow{}, fmt.Errorf("workflow %s: read workflow.json: %w", absDir, err)
	}

	top, err := ParseManifest(manifestBytes)
	if err != nil {
		return LoadedWorkflow{}, err
	}

	if i := slices.IndexFunc(outer, func(o outerWorkflow) bool { return o.dir == realDir }); i >= 0 {
		var path []string
		for _, o := range outer[i:] {
			path = append(path, o.name)
		}
		return LoadedWorkflow{}, fmt.Errorf("workflow: %q contains itself: %s", top.Name, strings.Join(append(path, top.Name), " -> "))
	}
	outer = append(slices.Clone(outer), outerWorkflow{realDir, top.Name})
	inner := map[string]string{} // the digest of the workflow of each workflow step

	modules := make(map[string]PinnedModule)
	localDigests := make(map[string]string)

	pin := func(owner, rawRef string) (PinnedModule, error) {
		if IsRemoteModuleRef(rawRef) {
			if err := checkRemoteModuleRef(owner, rawRef); err != nil {
				return PinnedModule{}, err
			}
			return PinnedModule{Ref: rawRef}, nil
		}
		resolved, err := resolveLocalModuleRef(absDir, owner, rawRef)
		if err != nil {
			return PinnedModule{}, err
		}
		digest, ok := localDigests[resolved]
		if !ok {
			digest, err = DirDigest(resolved)
			if err != nil {
				return PinnedModule{}, fmt.Errorf("workflow: %s: %w", owner, err)
			}
			localDigests[resolved] = digest
		}
		return PinnedModule{Ref: resolved, Digest: digest}, nil
	}

	for i := range top.Steps {
		step := &top.Steps[i]
		switch step.Kind {
		case KindAgent, KindProcess:
			pinned, err := pin(fmt.Sprintf("step %q", step.ID), step.Module)
			if err != nil {
				return LoadedWorkflow{}, err
			}
			step.Module = pinned.Ref
			modules[step.ID] = pinned
			if pinned.Digest != "" {
				if err := checkStepCommands(step.ID, pinned.Ref); err != nil {
					return LoadedWorkflow{}, err
				}
			}
		case KindWorkflow:
			innerDir, err := findWorkflow(absDir, step.Workflow)
			if err != nil {
				return LoadedWorkflow{}, fmt.Errorf("workflow: step %q: %w", step.ID, err)
			}
			wf, err := loadWorkflow(innerDir, outer)
			if err != nil {
				return LoadedWorkflow{}, fmt.Errorf("step %q: %w", step.ID, err)
			}
			step.Inner = &InnerWorkflow{Dir: wf.Dir, Digest: wf.Digest, Topology: wf.Topology, Modules: wf.Modules}
			inner[step.ID] = wf.Digest
			if err := top.checkInside(*step); err != nil {
				return LoadedWorkflow{}, err
			}
		case KindGate:
			if step.Page == nil {
				continue
			}
			pinned, err := pin(fmt.Sprintf("gate %q page", step.ID), step.Page.Module)
			if err != nil {
				return LoadedWorkflow{}, err
			}
			page := *step.Page
			page.Module = pinned.Ref
			step.Page = &page
			modules[fmt.Sprintf("gate:%s:page", step.ID)] = pinned
		}
	}

	for _, artName := range slices.Sorted(maps.Keys(top.Feedback.Artifacts)) {
		art := top.Feedback.Artifacts[artName]
		changed := false
		for j := range art.Methods {
			if art.Methods[j].Kind != MethodAnnotate {
				continue
			}
			owner := fmt.Sprintf("feedback artifact %q annotate method", artName)
			pinned, err := pin(owner, art.Methods[j].Module)
			if err != nil {
				return LoadedWorkflow{}, err
			}
			art.Methods[j].Module = pinned.Ref
			changed = true
			modules[fmt.Sprintf("feedback:%s:%d", artName, j)] = pinned
		}
		if changed {
			top.Feedback.Artifacts[artName] = art
		}
	}

	if len(outer) > 1 {
		for i := range top.Steps {
			if _, local := localDigests[top.Steps[i].Module]; !local {
				continue
			}
			if top.Steps[i].ModuleDigest, err = codeDigest(top.Steps[i].Module); err != nil {
				return LoadedWorkflow{}, fmt.Errorf("workflow: step %q: %w", top.Steps[i].ID, err)
			}
		}
	}

	depDigests := make(map[string]string)
	for _, modDir := range slices.Sorted(maps.Keys(localDigests)) {
		deps, err := pyprojectLocalPathDeps(modDir)
		if err != nil {
			return LoadedWorkflow{}, err
		}
		for _, depDir := range deps {
			if _, seen := localDigests[depDir]; seen {
				continue
			}
			if _, seen := depDigests[depDir]; seen {
				continue
			}
			digest, err := DirDigest(depDir)
			if err != nil {
				return LoadedWorkflow{}, fmt.Errorf("workflow: local dependency %s: %w", depDir, err)
			}
			depDigests[depDir] = digest
		}
	}

	digest := workflowDigest(absDir, manifestBytes, modules, depDigests, inner)
	return LoadedWorkflow{
		Dir:      absDir,
		Topology: top,
		Digest:   digest,
		Modules:  modules,
	}, nil
}

// IsRemoteModuleRef reports whether ref is a remote module reference rather
// than a local filesystem path.
func IsRemoteModuleRef(ref string) bool {
	if ref == "" {
		return false
	}
	if strings.HasPrefix(ref, "/") || strings.HasPrefix(ref, "./") || strings.HasPrefix(ref, "../") || ref == "." || ref == ".." || filepath.IsAbs(ref) {
		return false
	}
	if strings.Contains(ref, "://") {
		return true
	}
	first := ref
	if i := strings.IndexByte(first, '/'); i >= 0 {
		first = first[:i]
	}
	if first == "" || strings.HasPrefix(first, ".") {
		return false
	}
	return strings.Contains(first, ".") || strings.Contains(first, ":")
}

func checkRemoteModuleRef(owner, ref string) error {
	if strings.ContainsAny(ref, " \t\r\n") {
		return fmt.Errorf("workflow: %s: remote module reference %q must not contain whitespace", owner, ref)
	}
	if strings.HasPrefix(strings.ToLower(ref), "oci://") {
		return fmt.Errorf("workflow: %s: OCI module reference %q is not supported", owner, ref)
	}

	rest := ref
	if scheme, after, hasScheme := strings.Cut(ref, "://"); hasScheme {
		switch strings.ToLower(scheme) {
		case "https", "http", "ssh", "git":
			rest = after
		default:
			return fmt.Errorf("workflow: %s: unsupported module reference scheme %q in %q", owner, scheme, ref)
		}
	}

	host, pathPart, ok := strings.Cut(rest, "/")
	if !ok || host == "" || pathPart == "" {
		return fmt.Errorf("workflow: %s: remote module reference %q must name a Git repository and explicit @ref", owner, ref)
	}

	at := strings.LastIndexByte(pathPart, '@')
	if at <= 0 {
		return fmt.Errorf("workflow: %s: remote module reference %q must carry an explicit @ref", owner, ref)
	}
	repoPath := pathPart[:at]
	version := pathPart[at+1:]
	if strings.HasPrefix(repoPath, "/") || strings.HasSuffix(repoPath, "/") || version == "" {
		return fmt.Errorf("workflow: %s: remote module reference %q must carry a non-empty @ref", owner, ref)
	}
	if strings.Contains(version, ":") {
		return fmt.Errorf("workflow: %s: remote module reference %q has invalid @ref %q", owner, ref, version)
	}
	return nil
}

func resolveLocalModuleRef(wfDir, owner, rawRef string) (string, error) {
	resolved := rawRef
	if !filepath.IsAbs(resolved) {
		resolved = filepath.Join(wfDir, resolved)
	}
	resolved, err := filepath.Abs(resolved)
	if err != nil {
		return "", fmt.Errorf("workflow: %s: resolve module %q: %w", owner, rawRef, err)
	}
	info, err := os.Stat(resolved)
	if err != nil {
		return "", fmt.Errorf("workflow: %s: local module %q (%s): %w", owner, rawRef, resolved, err)
	}
	if !info.IsDir() {
		return "", fmt.Errorf("workflow: %s: local module %q (%s) is not a directory", owner, rawRef, resolved)
	}
	tomlPath := filepath.Join(resolved, "dagger-module.toml")
	tomlInfo, err := os.Stat(tomlPath)
	if err != nil {
		return "", fmt.Errorf("workflow: %s: local module %q (%s) is missing dagger-module.toml: %w", owner, rawRef, resolved, err)
	}
	if tomlInfo.IsDir() {
		return "", fmt.Errorf("workflow: %s: local module %q (%s) has a directory at dagger-module.toml", owner, rawRef, resolved)
	}
	return resolved, nil
}

func workflowDigest(wfDir string, manifestBytes []byte, modules map[string]PinnedModule, depDigests, inner map[string]string) string {
	h := sha256.New()
	manifestSum := sha256.Sum256(manifestBytes)
	fmt.Fprintf(h, "workflow.json\x00%x\n", manifestSum)

	for _, key := range slices.Sorted(maps.Keys(modules)) {
		m := modules[key]
		if m.Digest != "" {
			fmt.Fprintf(h, "module\x00%s\x00local\x00%s\n", key, m.Digest)
		} else {
			fmt.Fprintf(h, "module\x00%s\x00remote\x00%s\n", key, m.Ref)
		}
	}

	for _, depDir := range slices.Sorted(maps.Keys(depDigests)) {
		label := depDir
		if rel, err := filepath.Rel(wfDir, depDir); err == nil {
			label = filepath.ToSlash(rel)
		}
		fmt.Fprintf(h, "dep\x00%s\x00%s\n", label, depDigests[depDir])
	}

	for _, step := range slices.Sorted(maps.Keys(inner)) {
		fmt.Fprintf(h, "workflow\x00%s\x00%s\n", step, inner[step])
	}

	return hex.EncodeToString(h.Sum(nil))
}

// pyprojectLocalPathDeps returns existing local directories referenced via
// path = "..." under [tool.uv.sources] in modDir/pyproject.toml.
func pyprojectLocalPathDeps(modDir string) ([]string, error) {
	data, err := os.ReadFile(filepath.Join(modDir, "pyproject.toml"))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("module %s: read pyproject.toml: %w", modDir, err)
	}

	seen := make(map[string]struct{})
	var section string
	for _, rawLine := range strings.Split(string(data), "\n") {
		line := strings.TrimSpace(stripTOMLComment(rawLine))
		if line == "" {
			continue
		}
		if strings.HasPrefix(line, "[[") && strings.HasSuffix(line, "]]") {
			section = ""
			continue
		}
		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			section = strings.TrimSpace(line[1 : len(line)-1])
			continue
		}

		var rawPath string
		switch {
		case section == "tool.uv.sources":
			key, val, ok := strings.Cut(line, "=")
			if !ok {
				continue
			}
			val = strings.TrimSpace(val)
			if strings.HasPrefix(val, "{") && strings.HasSuffix(val, "}") {
				rawPath = extractTOMLInlinePath(val[1 : len(val)-1])
			} else if strings.HasSuffix(strings.TrimSpace(key), ".path") {
				rawPath = unquoteTOMLString(val)
			}
		case strings.HasPrefix(section, "tool.uv.sources."):
			key, val, ok := strings.Cut(line, "=")
			if !ok || strings.TrimSpace(key) != "path" {
				continue
			}
			rawPath = unquoteTOMLString(strings.TrimSpace(val))
		default:
			continue
		}

		if rawPath == "" {
			continue
		}
		depPath := rawPath
		if !filepath.IsAbs(depPath) {
			depPath = filepath.Join(modDir, depPath)
		}
		depPath, err := filepath.Abs(depPath)
		if err != nil {
			continue
		}
		if info, err := os.Stat(depPath); err == nil && info.IsDir() {
			seen[depPath] = struct{}{}
		}
	}

	return slices.Sorted(maps.Keys(seen)), nil
}

func stripTOMLComment(line string) string {
	var quote byte
	escaped := false
	for i := 0; i < len(line); i++ {
		c := line[i]
		if quote != 0 {
			if quote == '"' && escaped {
				escaped = false
				continue
			}
			if quote == '"' && c == '\\' {
				escaped = true
				continue
			}
			if c == quote {
				quote = 0
			}
			continue
		}
		switch c {
		case '"', '\'':
			quote = c
		case '#':
			return line[:i]
		}
	}
	return line
}

func extractTOMLInlinePath(inner string) string {
	for _, field := range splitTOMLInline(inner) {
		key, val, ok := strings.Cut(field, "=")
		if !ok || strings.TrimSpace(key) != "path" {
			continue
		}
		return unquoteTOMLString(strings.TrimSpace(val))
	}
	return ""
}

func splitTOMLInline(s string) []string {
	var parts []string
	var quote byte
	escaped := false
	start := 0
	for i := 0; i < len(s); i++ {
		c := s[i]
		if quote != 0 {
			if quote == '"' && escaped {
				escaped = false
				continue
			}
			if quote == '"' && c == '\\' {
				escaped = true
				continue
			}
			if c == quote {
				quote = 0
			}
			continue
		}
		switch c {
		case '"', '\'':
			quote = c
		case ',':
			parts = append(parts, s[start:i])
			start = i + 1
		}
	}
	parts = append(parts, s[start:])
	return parts
}

func unquoteTOMLString(s string) string {
	if len(s) < 2 {
		return ""
	}
	if s[0] == '"' && s[len(s)-1] == '"' {
		if u, err := strconv.Unquote(s); err == nil {
			return u
		}
		return ""
	}
	if s[0] == '\'' && s[len(s)-1] == '\'' {
		return s[1 : len(s)-1]
	}
	return ""
}
