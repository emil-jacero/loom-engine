package kernel

// A fact is a name and a value that belong to one revision of an artifact.
// The kernel sets the facts whose names start with FactPrefix. A step or a
// person sets the others.

// FactPrefix starts the name of every fact that the kernel sets.
const FactPrefix = "loom."

// CheckFacts checks the facts that a step or a person sets. It holds no rule
// yet: slice S3 of artifact-model writes the rules.
func CheckFacts(facts map[string]string) error {
	return nil
}

// Address returns the address of the artifact of this name: loom: and the
// name.
func Address(name string) string {
	return "loom:" + name
}
