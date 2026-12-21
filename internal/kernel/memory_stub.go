package kernel

// Compile-only stubs of slot-to-memory S1. The code of the slice replaces
// them with the renamed types and functions (decisions.md, the Go names).

// MemoryDecl is one declared memory of a workflow (stub).
type MemoryDecl struct {
	Description string
	Write       bool
}

// BoundMemory is what a bound memory of a run holds (stub).
type BoundMemory = FilledSlot

// BindMemory resolves a memory of a workflow to one revision of a project
// artifact (stub).
func (s *SQLite) BindMemory(t Topology, memory, artifact string, revision int) (BoundMemory, error) {
	panic("not implemented")
}
