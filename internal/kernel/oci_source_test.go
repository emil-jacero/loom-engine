package kernel

import (
	"strings"
	"testing"
)

// The unit tests of the source text, slice S4 of the change outside-kinds:
// an OCI source names a registry, a repository, and a tag or a digest.

// appDigest is the digest of a manifest, as a person types it.
const appDigest = "sha256:0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"

func TestParseSourceReadsAnOCISourceWithATag(t *testing.T) {
	// Scenario: An OCI artifact becomes a pointer
	// Fails when: a source that starts with oci:// is not read as an OCI artifact, its place is not the registry and the repository, or its name is not the tag, such as when the port of a registry is read as the tag
	for _, tc := range []struct{ name, text, place, ref string }{
		{"a registry", "oci://registry.example/charts/app:1.2", "registry.example/charts/app", "1.2"},
		{"a registry with a port", "oci://registry.example:5000/charts/app:1.2", "registry.example:5000/charts/app", "1.2"},
		{"localhost with a port", "oci://localhost:5000/charts/app:1.2", "localhost:5000/charts/app", "1.2"},
		{"localhost with no port", "oci://localhost/charts/app:1.2", "localhost/charts/app", "1.2"},
		{"an IPv6 address with a port", "oci://[::1]:5000/charts/app:1.2", "[::1]:5000/charts/app", "1.2"},
		{"a repository of one part", "oci://registry.example/app:1.2", "registry.example/app", "1.2"},
		{"a repository of four parts", "oci://registry.example/team/wood/charts/app:1.2", "registry.example/team/wood/charts/app", "1.2"},
		{"Docker Hub", "oci://docker.io/library/alpine:3", "docker.io/library/alpine", "3"},
		{"a tag with a hyphen inside", "oci://registry.example/charts/app:v1.2-rc_1", "registry.example/charts/app", "v1.2-rc_1"},
	} {
		t.Run(tc.name, func(t *testing.T) { mustReadOCI(t, tc.text, tc.place, tc.ref) })
	}
}

func TestParseSourceReadsAnOCISourceWithADigest(t *testing.T) {
	// Scenario: A digest is taken
	// Fails when: the text after the at sign of an OCI source is not its name, the digest loses its sha256:, or the place keeps a part of the digest
	for _, tc := range []struct{ name, text, place string }{
		{"a registry", "oci://registry.example/charts/app@" + appDigest, "registry.example/charts/app"},
		{"a registry with a port", "oci://127.0.0.1:5000/charts/app@" + appDigest, "127.0.0.1:5000/charts/app"},
	} {
		t.Run(tc.name, func(t *testing.T) { mustReadOCI(t, tc.text, tc.place, appDigest) })
	}
}

// mustReadOCI checks that the text is an OCI source with this place and name.
func mustReadOCI(t *testing.T, text, place, ref string) {
	t.Helper()
	got, err := ParseSource(text)
	if err != nil {
		t.Fatalf("ParseSource(%q): %v", text, err)
	}
	if want := (Source{Type: SourceOCI, Text: text, Place: place, Ref: ref}); got != want {
		t.Errorf("ParseSource(%q) is %+v, want %+v", text, got, want)
	}
}

func TestParseSourceRefusesAnOCISourceWithNoTag(t *testing.T) {
	// Scenario: An OCI source with no tag is refused
	// Fails when: an OCI source with no tag and no digest is taken, such as with the port of its registry read as the tag or with the tag latest filled in, or the message does not say that a tag or a digest is missing
	for _, tc := range []struct{ name, text string }{
		{"no tag", "oci://registry.example/charts/app"},
		{"a port and no tag", "oci://localhost:5000/charts/app"},
		{"a colon with nothing after it", "oci://registry.example/charts/app:"},
		{"an at sign with nothing after it", "oci://registry.example/charts/app@"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			mustSay(t, refusedSource(t, tc.text), "tag", "digest", "missing")
		})
	}
}

func TestParseSourceRefusesAnOCISourceThatIsNotOneThing(t *testing.T) {
	// Scenario: An OCI source with no tag is refused
	// Fails when: an OCI source with no registry, with no repository, or with a name that is no tag and no digest is taken, so that Loom calls a registry with it or reads it as a local file
	for _, tc := range []struct{ name, text string }{
		{"nothing", "oci://"},
		{"no registry", "oci:///charts/app:1.2"},
		{"a registry alone", "oci://registry.example"},
		{"no repository", "oci://registry.example/:1.2"},
		{"no repository and a digest", "oci://registry.example/@" + appDigest},
		{"a short name whose tag reads as a port", "oci://alpine:3"},
		{"a short name", "oci://app:1.2"},
		{"an empty part of the repository", "oci://registry.example/charts//app:1.2"},
		{"a repository with a step up", "oci://registry.example/../charts/app:1.2"},
		{"a digest that is one digit too short", "oci://registry.example/charts/app@" + appDigest[:len(appDigest)-1]},
		{"a digest that is one digit too long", "oci://registry.example/charts/app@" + appDigest + "0"},
		{"a digest with a letter that is no hex digit", "oci://registry.example/charts/app@" + appDigest[:len(appDigest)-1] + "g"},
		{"a digest of an unknown form", "oci://registry.example/charts/app@md5:0123456789abcdef0123456789abcdef"},
		{"a digest with no form", "oci://registry.example/charts/app@" + strings.TrimPrefix(appDigest, "sha256:")},
		{"a tag after the at sign", "oci://registry.example/charts/app@1.2"},
		{"a tag and a digest", "oci://registry.example/charts/app:1.2@" + appDigest},
		{"two tags", "oci://registry.example/charts/app:1.2:1.3"},
		{"a tag that starts with a hyphen", "oci://registry.example/charts/app:-x"},
		{"a tag with a query", "oci://registry.example/charts/app:1.2?page=1"},
		{"a tag with a space", "oci://registry.example/charts/app:1.2 "},
	} {
		t.Run(tc.name, func(t *testing.T) { refusedSource(t, tc.text) })
	}
}

func TestParseSourceRefusesAUserNameInAnOCISource(t *testing.T) {
	// Scenario: A user name with no password in an OCI source is refused
	// Fails when: a user name before the registry of an OCI source is taken as a part of the registry, the message does not say that a source holds no login, or the message prints the user name
	for _, text := range []string{
		"oci://token@registry.example/charts/app:1.2",
		"oci://token@registry.example/charts/app@" + appDigest,
		"oci://token@registry.example/charts/app",
		"oci://token:@registry.example/charts/app:1.2",
	} {
		t.Run(text, func(t *testing.T) {
			message := refusedSource(t, text)
			mustSay(t, message, "holds no login")
			if strings.Contains(message, "token") {
				t.Errorf("the message %q prints the user name", message)
			}
		})
	}
}
