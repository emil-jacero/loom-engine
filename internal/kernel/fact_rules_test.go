package kernel

import (
	"strings"
	"testing"
)

// The unit tests of slice S3 of the change artifact-model, at the seam Fact
// rules: CheckFacts refuses each fact that a step or a person sets and that
// breaks a rule of a name or of a value, and takes each fact that keeps the
// rules. Each rule is tested at each edge, on both sides.

// mustTakeFacts fails the test when CheckFacts refuses these facts.
func mustTakeFacts(t *testing.T, facts map[string]string) {
	t.Helper()
	if err := CheckFacts(facts); err != nil {
		t.Errorf("CheckFacts(%q) = %v, want no error", facts, err)
	}
}

// mustRefuseFact fails the test when CheckFacts takes these facts, or when
// its error does not name the fact and hold each of the parts.
func mustRefuseFact(t *testing.T, facts map[string]string, fact string, parts ...string) {
	t.Helper()
	err := CheckFacts(facts)
	if err == nil {
		t.Fatalf("CheckFacts took the fact %.80q with the value %.80q, want an error that names the fact", fact, facts[fact])
	}
	for _, p := range append([]string{fact}, parts...) {
		if !strings.Contains(err.Error(), p) {
			t.Errorf("the error of CheckFacts for the fact %.80q does not hold %q: %v", fact, p, err)
		}
	}
}

func TestCheckFactsTakesANameThatKeepsTheRule(t *testing.T) {
	// Scenario: A fact name that breaks the rule is refused
	// Fails when: CheckFacts refuses a name of lowercase letters, digits, dots, hyphens and underscores that starts with a letter
	for _, name := range []string{"a", "source", "z9", "a.b-c_d9", "x-", "y.", "w_", "year2026"} {
		t.Run(name, func(t *testing.T) {
			mustTakeFacts(t, map[string]string{name: "feed"})
		})
	}
}

func TestCheckFactsRefusesANameThatBreaksTheRule(t *testing.T) {
	// Scenario: A fact name that breaks the rule is refused
	// Fails when: CheckFacts takes a name with an uppercase letter, a space, a slash or another character outside the rule, a name that does not start with a letter, or an empty name
	for _, name := range []string{"Source", "sourcE", "my source", "a/b", "a:b", "a=b", "café", "1source", ".source", "-source", "_source"} {
		t.Run(name, func(t *testing.T) {
			mustRefuseFact(t, map[string]string{name: "feed"}, name)
		})
	}
}

func TestCheckFactsRefusesAnEmptyName(t *testing.T) {
	// Scenario: A fact name that breaks the rule is refused
	// Fails when: CheckFacts takes a fact with an empty name
	if err := CheckFacts(map[string]string{"": "feed"}); err == nil {
		t.Error("CheckFacts took a fact with an empty name")
	}
}

func TestCheckFactsTakesANameOf64Characters(t *testing.T) {
	// Scenario: A fact name that breaks the rule is refused
	// Fails when: CheckFacts refuses a name of 64 characters, the most that the rule allows
	mustTakeFacts(t, map[string]string{"a" + strings.Repeat("b", 63): "feed"})
}

func TestCheckFactsRefusesANameOf65Characters(t *testing.T) {
	// Scenario: A fact name that breaks the rule is refused
	// Fails when: CheckFacts takes a name of 65 characters
	name := "a" + strings.Repeat("b", 64)
	mustRefuseFact(t, map[string]string{name: "feed"}, name)
}

func TestCheckFactsRefusesANameOfTheKernel(t *testing.T) {
	// Scenario: A fact name of the kernel is refused
	// Fails when: CheckFacts takes a name that starts with loom., or its error does not say that such names belong to the kernel
	for _, name := range []string{"loom.maker", "loom.digest", "loom.media_type", "loom.time", "loom.why", "loom.run", "loom.step", "loom.other", "loom.x"} {
		t.Run(name, func(t *testing.T) {
			mustRefuseFact(t, map[string]string{name: "me"}, name, "loom.", "kernel")
		})
	}
}

func TestCheckFactsTakesANameThatOnlyLooksLikeTheKernel(t *testing.T) {
	// Scenario: A fact name of the kernel is refused
	// Fails when: CheckFacts refuses a name that does not start with loom., such as loom, loomx.a or a.loom.b
	for _, name := range []string{"loom", "loomx.a", "loom-a", "loom_a", "a.loom.b"} {
		t.Run(name, func(t *testing.T) {
			mustTakeFacts(t, map[string]string{name: "me"})
		})
	}
}

func TestCheckFactsRefusesAnEmptyValue(t *testing.T) {
	// Scenario: A fact with an empty value is refused
	// Fails when: CheckFacts takes a fact whose value is empty, or its error does not name the fact
	mustRefuseFact(t, map[string]string{"source": ""}, "source")
}

func TestCheckFactsTakesAValueOfOneCharacter(t *testing.T) {
	// Scenario: A fact with an empty value is refused
	// Fails when: CheckFacts refuses a value of one character, the shortest that is not empty
	mustTakeFacts(t, map[string]string{"source": "x"})
}

func TestCheckFactsRefusesAValueOfTwoLines(t *testing.T) {
	// Scenario: A fact value of two lines is refused
	// Fails when: CheckFacts takes a value that holds a line break, or its error does not name the fact
	for what, value := range map[string]string{
		"a line break in the middle": "feed\nmail",
		"a line break at the end":    "feed\n",
		"a line break at the start":  "\nfeed",
		"a line break of Windows":    "feed\r\nmail",
	} {
		t.Run(what, func(t *testing.T) {
			mustRefuseFact(t, map[string]string{"source": value}, "source")
		})
	}
}

func TestCheckFactsTakesAValueOfOneLineWithSpaces(t *testing.T) {
	// Scenario: A fact value of two lines is refused
	// Fails when: CheckFacts refuses a value of one line that holds spaces and punctuation
	mustTakeFacts(t, map[string]string{"source": "the feed of 2026: EU, TED"})
}

func TestCheckFactsTakesAValueOf1000Characters(t *testing.T) {
	// Scenario: A fact value that is too long is refused
	// Fails when: CheckFacts refuses a value of 1000 characters, the most that the rule allows, also when each character takes two bytes
	mustTakeFacts(t, map[string]string{"source": strings.Repeat("a", 1000)})
	mustTakeFacts(t, map[string]string{"source": strings.Repeat("é", 1000)})
}

func TestCheckFactsRefusesAValueOf1001Characters(t *testing.T) {
	// Scenario: A fact value that is too long is refused
	// Fails when: CheckFacts takes a value of 1001 characters, or its error does not name the fact
	mustRefuseFact(t, map[string]string{"source": strings.Repeat("a", 1001)}, "source")
	mustRefuseFact(t, map[string]string{"source": strings.Repeat("é", 1001)}, "source")
}

func TestCheckFactsNamesTheFirstFactByName(t *testing.T) {
	// Scenario: A fact name that breaks the rule is refused
	// Fails when: the error of CheckFacts names another fact than the first one that breaks a rule, in the order of the sorted names
	facts := map[string]string{"zeta": "", "beta": "ok", "alpha": ""}
	err := CheckFacts(facts)
	if err == nil {
		t.Fatalf("CheckFacts(%q) = nil, want an error", facts)
	}
	if !strings.Contains(err.Error(), "alpha") || strings.Contains(err.Error(), "zeta") {
		t.Errorf("the error does not name alpha alone: %v", err)
	}
}
