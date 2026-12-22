package kernel

// SourceType says what kind of thing a source names.
type SourceType string

const (
	SourceFile SourceType = "file"
	SourceWeb  SourceType = "web"
	SourceGit  SourceType = "git"
	SourceOCI  SourceType = "oci"
)

// Source is what a person typed after the name in loom artifact add. Text is
// the text as typed. Place and Ref are empty for a file and a web page.
type Source struct {
	Type  SourceType
	Text  string
	Place string
	Ref   string
}

// ParseSource reads what a person typed.
func ParseSource(text string) (Source, error) {
	panic("not implemented")
}
