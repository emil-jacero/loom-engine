package kernel

import (
	"strings"
	"testing"

	"github.com/emil-jacero/loom-engine/internal/kernel/testdata/ociregistry"
)

// The tests of the storage kind oci, slice S4 of the change outside-kinds:
// the names, the record, the limits and the failures. A registry in the test
// process stands in for the real one, so no program outside Go is needed.

// ociSource is the source of this name in the repository charts/app of the
// registry at this host.
func ociSource(host, ref string) Source {
	separator := ":"
	if strings.HasPrefix(ref, "sha256:") {
		separator = "@"
	}
	place := host + "/charts/app"
	return Source{Type: SourceOCI, Text: "oci://" + place + separator + ref, Place: place, Ref: ref}
}

// appRegistry starts the registry with the manifest App under the tag 1.2 of
// charts/app, and keeps the login files of the person away.
func appRegistry(t *testing.T, r *ociregistry.Registry) *ociregistry.Registry {
	t.Helper()
	ociregistry.NoLogins(t)
	r.Put("charts/app", "1.2", ociregistry.Manifest{MediaType: ociregistry.ImageManifest, Content: ociregistry.App})
	return r.Start(t)
}

// mustResolveApp checks that the name at the host is the manifest App.
func mustResolveApp(t *testing.T, host, ref string) {
	t.Helper()
	got, err := OCIKind{}.Resolve(t.Context(), ociSource(host, ref))
	if err != nil {
		t.Fatalf("Resolve of %q at %s: %v", ref, host, err)
	}
	want := Pointer{Place: host + "/charts/app", ContentID: ociregistry.AppDigest, MediaType: ociregistry.ImageManifest}
	if got != want {
		t.Errorf("Resolve of %q is %+v, want %+v", ref, got, want)
	}
}

// ociRefused checks that the name at the host is refused, and returns the
// error text.
func ociRefused(t *testing.T, host, ref string) string {
	t.Helper()
	got, err := OCIKind{}.Resolve(t.Context(), ociSource(host, ref))
	if err == nil {
		t.Fatalf("Resolve of %q is %+v, want an error", ref, got)
	}
	return err.Error()
}

// ociReadRefused checks that a read of the digest at the host fails and
// returns no bytes, and returns the error text.
func ociReadRefused(t *testing.T, host, digest string) string {
	t.Helper()
	got, err := OCIKind{}.Read(t.Context(), host+"/charts/app", digest)
	if err == nil {
		t.Fatalf("Read of %s gives %d bytes, want an error", digest, len(got))
	}
	if len(got) != 0 {
		t.Errorf("the refused read of %s returns the bytes %q too", digest, got)
	}
	return err.Error()
}

func TestOCIKindResolvesATagToItsDigest(t *testing.T) {
	// Scenario: An OCI artifact becomes a pointer
	// Fails when: a tag gives another digest than that of its manifest, such as that of another tag, or the pointer has another place or media type
	for _, tc := range []struct {
		name     string
		registry *ociregistry.Registry
	}{
		{"a registry that asks for nothing", &ociregistry.Registry{}},
		{"a public registry that wants a token", &ociregistry.Registry{Token: true}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := appRegistry(t, tc.registry)
			r.Put("charts/app", "1.3", ociregistry.Manifest{MediaType: ociregistry.ImageManifest, Content: ociregistry.OtherApp})
			mustResolveApp(t, r.Host, "1.2")
		})
	}
}

func TestOCIKindTakesADigest(t *testing.T) {
	// Scenario: A digest is taken
	// Fails when: a digest is looked up as a tag, or gives another digest, after the tag moved so that no tag names the manifest
	r := appRegistry(t, &ociregistry.Registry{})
	r.Put("charts/app", "1.2", ociregistry.Manifest{MediaType: ociregistry.ImageManifest, Content: ociregistry.OtherApp})
	mustResolveApp(t, r.Host, ociregistry.AppDigest)
}

func TestOCIKindGivesTheMediaTypeOfTheRegistry(t *testing.T) {
	// Scenario: A pointer has the media type of its record
	// Fails when: a manifest of a common media type is not asked for or gets another media type than the one that the registry names
	for _, mediaType := range []string{ociregistry.ImageManifest, ociregistry.ImageIndex, ociregistry.DockerManifest, ociregistry.DockerList} {
		t.Run(mediaType, func(t *testing.T) {
			r := appRegistry(t, &ociregistry.Registry{})
			r.Put("charts/app", "2.0", ociregistry.Manifest{MediaType: mediaType, Content: ociregistry.OtherApp})
			got, err := OCIKind{}.Resolve(t.Context(), ociSource(r.Host, "2.0"))
			if err != nil {
				t.Fatalf("Resolve: %v", err)
			}
			if got.MediaType != mediaType || got.ContentID != ociregistry.OtherDigest {
				t.Errorf("the pointer is %+v, want the media type %s and the digest %s", got, mediaType, ociregistry.OtherDigest)
			}
		})
	}
}

func TestOCIKindGivesTheGeneralMediaTypeForNone(t *testing.T) {
	// Scenario: A manifest with no media type gets the general one
	// Fails when: a manifest whose answer names no media type, or a text that is none, is refused, or its pointer has another media type than application/octet-stream, such as that text
	for _, tc := range []struct {
		name string
		sent []string
	}{
		{"no header", []string{}},
		{"an empty header", []string{""}},
		{"one word", []string{"manifest"}},
		{"nothing after the slash", []string{"application/"}},
		{"nothing before the slash", []string{"/json"}},
		{"a space inside", []string{"application/oci manifest"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := appRegistry(t, &ociregistry.Registry{ContentType: tc.sent})
			mustResolveAs(t, r.Host, "application/octet-stream")
		})
	}
}

func TestOCIKindCutsTheParameterOfAMediaType(t *testing.T) {
	// Scenario: A pointer has the media type of its record
	// Fails when: a media type with a parameter keeps the parameter, or is taken for a text that is no media type
	for _, sent := range []string{ociregistry.ImageManifest + "; charset=utf-8", ociregistry.ImageManifest + ";charset=utf-8;version=1"} {
		t.Run(sent, func(t *testing.T) {
			r := appRegistry(t, &ociregistry.Registry{ContentType: []string{sent}})
			mustResolveAs(t, r.Host, "application/vnd.oci.image.manifest.v1+json")
		})
	}
}

// mustResolveAs checks that the tag 1.2 at the host is the manifest App with
// this media type.
func mustResolveAs(t *testing.T, host, mediaType string) {
	t.Helper()
	got, err := OCIKind{}.Resolve(t.Context(), ociSource(host, "1.2"))
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if got.MediaType != mediaType || got.ContentID != ociregistry.AppDigest {
		t.Errorf("the pointer is %+v, want the media type %s and the digest %s", got, mediaType, ociregistry.AppDigest)
	}
}

func TestOCIKindReadsTheManifestByteForByte(t *testing.T) {
	// Scenario: Show prints the manifest
	// Fails when: the record is not the content that the registry holds, such as one in another JSON form or with the empty line at its end cut off
	for _, mediaType := range []string{ociregistry.ImageManifest, ociregistry.ImageIndex, ociregistry.DockerManifest, ociregistry.DockerList} {
		t.Run(mediaType, func(t *testing.T) {
			r := appRegistry(t, &ociregistry.Registry{})
			r.Put("charts/app", "1.2", ociregistry.Manifest{MediaType: mediaType, Content: ociregistry.App})
			got, err := OCIKind{}.Read(t.Context(), r.Host+"/charts/app", ociregistry.AppDigest)
			if err != nil {
				t.Fatalf("Read: %v", err)
			}
			if string(got) != ociregistry.App {
				t.Errorf("the record is %q, want %q", got, ociregistry.App)
			}
		})
	}
}

func TestOCIKindRefusesAManifestThatDoesNotMatch(t *testing.T) {
	// Scenario: A manifest that does not match is refused
	// Fails when: bytes whose digest is not the content id are returned or become a pointer, the message does not say that the content does not match and name the place, or the message holds a part of the bytes
	for _, tc := range []struct{ name, wrong string }{
		{"another manifest", ociregistry.OtherApp},
		{"the manifest with its last byte cut off", ociregistry.App[:len(ociregistry.App)-1]},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := appRegistry(t, &ociregistry.Registry{Wrong: tc.wrong})
			for what, message := range map[string]string{
				"Read":    ociReadRefused(t, r.Host, ociregistry.AppDigest),
				"Resolve": ociRefused(t, r.Host, ociregistry.AppDigest),
			} {
				mustSay(t, message, "does not match", r.Host+"/charts/app")
				if strings.Contains(message, "annotations") {
					t.Errorf("the message of %s prints the bytes: %q", what, message)
				}
			}
		})
	}
}

func TestOCIKindTakesNoDigestOnTheWordOfTheRegistry(t *testing.T) {
	// Scenario: A manifest that does not match is refused
	// Fails when: the digest that a registry names for a tag becomes the content id, although the bytes that it sends have another digest
	r := appRegistry(t, &ociregistry.Registry{Wrong: ociregistry.OtherApp})
	got, err := OCIKind{}.Resolve(t.Context(), ociSource(r.Host, "1.2"))
	// Loom can refuse the answer or take the digest of the bytes.
	if err == nil && got.ContentID != ociregistry.OtherDigest {
		t.Errorf("the content id is %s, but the registry sent bytes with the digest %s", got.ContentID, ociregistry.OtherDigest)
	}
}

// manifestOfSize returns a manifest of this many bytes.
func manifestOfSize(size int) string {
	const start, end = `{"schemaVersion":2,"annotations":{"title":"`, `"}}`
	return start + strings.Repeat("a", size-len(start)-len(end)) + end
}

func TestOCIKindRefusesAManifestOverTheLimit(t *testing.T) {
	// Scenario: A manifest that is too large is refused
	// Fails when: a manifest of 4 MiB and one byte becomes a pointer or is read, with or without its length, or the message does not name the limit of 4 MiB
	for name, noLength := range map[string]bool{"with its length": false, "without its length": true} {
		t.Run(name, func(t *testing.T) {
			r := appRegistry(t, &ociregistry.Registry{NoLength: noLength})
			digest := r.Put("charts/app", "big", ociregistry.Manifest{MediaType: ociregistry.ImageManifest, Content: manifestOfSize(4<<20 + 1)})
			mustSay(t, ociRefused(t, r.Host, "big"), "4 MiB")
			mustSay(t, ociReadRefused(t, r.Host, digest), "4 MiB")
		})
	}
}

func TestOCIKindTakesAManifestOfTheLimit(t *testing.T) {
	// Scenario: A manifest that is too large is refused
	// Fails when: a manifest of exactly 4 MiB is refused or cut, with or without its length
	for name, noLength := range map[string]bool{"with its length": false, "without its length": true} {
		t.Run(name, func(t *testing.T) {
			r := appRegistry(t, &ociregistry.Registry{NoLength: noLength})
			content := manifestOfSize(4 << 20)
			digest := r.Put("charts/app", "big", ociregistry.Manifest{MediaType: ociregistry.ImageManifest, Content: content})
			got, err := OCIKind{}.Resolve(t.Context(), ociSource(r.Host, "big"))
			if err != nil || got.ContentID != digest {
				t.Errorf("Resolve is %+v (%v), want the digest %s", got, err, digest)
			}
			record, err := OCIKind{}.Read(t.Context(), r.Host+"/charts/app", digest)
			if err != nil || string(record) != content {
				t.Errorf("Read gives %d bytes (%v), want the %d bytes of the manifest", len(record), err, len(content))
			}
		})
	}
}

func TestOCIKindReadsAManifestWithNoLength(t *testing.T) {
	// Scenario: A registry that leaves out the length is read
	// Fails when: a manifest whose answer has no Content-Length is refused by a resolve or by a read
	r := appRegistry(t, &ociregistry.Registry{NoLength: true})
	mustResolveApp(t, r.Host, "1.2")
	got, err := OCIKind{}.Read(t.Context(), r.Host+"/charts/app", ociregistry.AppDigest)
	if err != nil || string(got) != ociregistry.App {
		t.Errorf("Read gives %q (%v), want %q", got, err, ociregistry.App)
	}
}

func TestOCIKindNamesARegistryThatCannotBeReached(t *testing.T) {
	// Scenario: A registry that cannot be reached is named
	// Fails when: a read or a resolve at a registry that is down gives a record, or a message that does not name the registry
	r := appRegistry(t, &ociregistry.Registry{})
	r.Stop()
	mustSay(t, ociReadRefused(t, r.Host, ociregistry.AppDigest), r.Host)
	mustSay(t, ociRefused(t, r.Host, "1.2"), r.Host)
}

func TestOCIKindNamesATagThatDoesNotExist(t *testing.T) {
	// Scenario: A tag that does not exist is refused
	// Fails when: a tag, a digest or a repository that the registry does not hold gives a pointer, or the message does not name it and the place
	r := appRegistry(t, &ociregistry.Registry{})
	for _, ref := range []string{"9.9", ociregistry.OtherDigest} {
		mustSay(t, ociRefused(t, r.Host, ref), ref, r.Host+"/charts/app")
	}
	r.Empty()
	mustSay(t, ociRefused(t, r.Host, "1.2"), "1.2", r.Host+"/charts/app")
}

func TestOCIKindNamesThePlaceOfAManifestThatIsGone(t *testing.T) {
	// Scenario: A place that is gone fails and keeps the revision
	// Fails when: a read of a manifest that the registry no longer holds gives a record, such as one that Loom kept, or a message that does not name the place
	r := appRegistry(t, &ociregistry.Registry{})
	mustResolveApp(t, r.Host, "1.2")
	r.Empty()
	mustSay(t, ociReadRefused(t, r.Host, ociregistry.AppDigest), r.Host+"/charts/app")
}
