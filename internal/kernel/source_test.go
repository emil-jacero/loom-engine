package kernel

import "testing"

// The unit tests of the source text, slice S1 of the change outside-kinds:
// the start of a source says its kind, and any other text is a local file.

func TestParseSourceReadsAGitSource(t *testing.T) {
	// Scenario: A git commit becomes a pointer
	// Fails when: a source that starts with git+https://, git+http://, git+ssh:// or git+file:// is not read as git, its place keeps git+ or the name, or its name is not the text after the last at sign
	for _, tc := range []struct{ name, text, place, ref string }{
		{"file", "git+file:///srv/tool.git@main", "file:///srv/tool.git", "main"},
		{"https", "git+https://git.example/tool.git@main", "https://git.example/tool.git", "main"},
		{"http", "git+http://git.example/tool.git@main", "http://git.example/tool.git", "main"},
		{"ssh", "git+ssh://git.example/tool.git@main", "ssh://git.example/tool.git", "main"},
		{"a branch with a slash", "git+file:///srv/tool.git@fix/main", "file:///srv/tool.git", "fix/main"},
		{"an at sign in the path", "git+file:///srv/a@b/tool.git@main", "file:///srv/a@b/tool.git", "main"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := ParseSource(tc.text)
			if err != nil {
				t.Fatalf("ParseSource(%q): %v", tc.text, err)
			}
			want := Source{Type: SourceGit, Text: tc.text, Place: tc.place, Ref: tc.ref}
			if got != want {
				t.Errorf("ParseSource(%q) is %+v, want %+v", tc.text, got, want)
			}
		})
	}
}

func TestParseSourceReadsAnyOtherTextAsALocalFile(t *testing.T) {
	// Scenario: Any other text is a local file
	// Fails when: a text that starts with none of the forms of a source outside Loom is refused, is read as another kind than a file, or gets a place or a name
	for _, tc := range []struct{ name, text string }{
		{"a path", "./notes.md"},
		{"a bare name", "notes.md"},
		{"an absolute path", "/srv/notes.md"},
		{"an at sign in the name", "notes@main"},
		{"a path that holds the start of a git source", "./git+file:///srv/tool.git@main"},
		{"a git address without git+", "ssh://git.example/tool.git@main"},
		{"git+ with a transport that is no form", "git+ftp://git.example/tool.git@main"},
		{"git+file with one slash", "git+file:/srv/tool.git@main"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := ParseSource(tc.text)
			if err != nil {
				t.Fatalf("ParseSource(%q): %v", tc.text, err)
			}
			if want := (Source{Type: SourceFile, Text: tc.text}); got != want {
				t.Errorf("ParseSource(%q) is %+v, want %+v", tc.text, got, want)
			}
		})
	}
}
