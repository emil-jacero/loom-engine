package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/emil-jacero/loom-engine/internal/kernel/testdata/ociregistry"
)

// The command tests of slice S4 of the change outside-kinds for an OCI
// artifact. Each test runs the command entry with a real store in a temporary
// LOOM_HOME, against a registry in the test process.

// startApp starts the registry with the manifest App under the tag 1.2 of
// charts/app, with an empty store and no login file of docker or podman. It
// returns the login files, and the place of the artifact.
func startApp(t *testing.T, r *ociregistry.Registry) (logins *ociregistry.Logins, place string) {
	t.Helper()
	projectEnv(t)
	logins = ociregistry.NoLogins(t)
	r.Put("charts/app", "1.2", ociregistry.Manifest{MediaType: ociregistry.ImageManifest, Content: ociregistry.App})
	r.Start(t)
	return logins, r.Host + "/charts/app"
}

// mustAddApp adds the source as the artifact app, and checks that it prints
// revision 1 as a pointer to the manifest App.
func mustAddApp(t *testing.T, source string) {
	t.Helper()
	if got, want := loom(t, "artifact", "add", "app", source, "-m", "The app."), "loom:app@1 oci "+ociregistry.AppDigest+"\n"; got != want {
		t.Errorf("the add of %s printed %q, want %q", source, got, want)
	}
}

// showOfAppRefused shows the artifact app, which must fail and print nothing.
// It checks that the revision stays, and returns the error text.
func showOfAppRefused(t *testing.T) string {
	t.Helper()
	printed, refusal := loomRefused(t, "artifact", "show", "app")
	if printed != "" {
		t.Errorf("the refused show printed %q, want nothing", printed)
	}
	if got := factsOf(factsLines(t, "app@1"))["loom.digest"]; got != ociregistry.AppDigest {
		t.Errorf("after the refused show the digest of revision 1 is %q, want %q", got, ociregistry.AppDigest)
	}
	return refusal
}

func TestArtifactAddOfAnOCIArtifactPrintsThePointer(t *testing.T) {
	// Scenario: An OCI artifact becomes a pointer
	// Fails when: the add of an OCI source prints anything other than one line with the address and the number, the word oci and the digest that the tag names
	_, place := startApp(t, &ociregistry.Registry{})
	mustAddApp(t, "oci://"+place+":1.2")
}

func TestArtifactAddOfAnOCIArtifactByItsDigest(t *testing.T) {
	// Scenario: A digest is taken
	// Fails when: the add of an OCI source with a digest is refused, or its revision has another digest
	_, place := startApp(t, &ociregistry.Registry{})
	mustAddApp(t, "oci://"+place+"@"+ociregistry.AppDigest)
	if got := factsOf(factsLines(t, "app"))["loom.digest"]; got != ociregistry.AppDigest {
		t.Errorf("the digest of the revision is %q, want %q", got, ociregistry.AppDigest)
	}
}

func TestArtifactFactsOfAnOCIArtifact(t *testing.T) {
	// Scenario: A pointer has the media type of its record
	// Fails when: loom artifact facts shows another media type than the one that the manifest has at the registry, another storage kind than oci, or another place or source than the person named
	r := &ociregistry.Registry{}
	_, place := startApp(t, r)
	r.Put("charts/app", "1.2", ociregistry.Manifest{MediaType: ociregistry.ImageIndex, Content: ociregistry.App})
	mustAddApp(t, "oci://"+place+":1.2")
	facts := factsOf(factsLines(t, "app"))
	for name, want := range map[string]string{
		"loom.media_type":   "application/vnd.oci.image.index.v1+json",
		"loom.storage_kind": "oci",
		"loom.place":        place,
		"loom.source":       "oci://" + place + ":1.2",
	} {
		if got := facts[name]; got != want {
			t.Errorf("the fact %s is %q, want %q", name, got, want)
		}
	}
}

func TestArtifactShowOfAnOCIArtifactPrintsTheManifest(t *testing.T) {
	// Scenario: Show prints the manifest
	// Fails when: loom artifact show, with or without the number, prints anything other than the manifest byte for byte, or prints the manifest that the tag names after it moved
	r := &ociregistry.Registry{}
	_, place := startApp(t, r)
	mustAddApp(t, "oci://"+place+":1.2")
	r.Put("charts/app", "1.2", ociregistry.Manifest{MediaType: ociregistry.ImageManifest, Content: ociregistry.OtherApp})
	for _, arg := range []string{"app", "loom:app@1"} {
		if got := loom(t, "artifact", "show", arg); got != ociregistry.App {
			t.Errorf("loom artifact show %s printed %q, want %q", arg, got, ociregistry.App)
		}
	}
}

func TestAnOCIArtifactLeavesNoContentInTheStore(t *testing.T) {
	// Scenario: The store holds no content of a pointer
	// Fails when: an add or a show of an OCI artifact writes the manifest into the store
	_, place := startApp(t, &ociregistry.Registry{})
	mustAddApp(t, "oci://"+place+":1.2")
	loom(t, "artifact", "show", "app")
	mustNotBeInTheStore(t, "The first app")
	files, err := os.ReadDir(filepath.Join(os.Getenv("LOOM_HOME"), "artifacts"))
	if err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	if len(files) != 0 {
		t.Errorf("the folder of the artifacts holds %v, want nothing", files)
	}
}

func TestArtifactShowRefusesAManifestThatDoesNotMatch(t *testing.T) {
	// Scenario: A manifest that does not match is refused
	// Fails when: loom artifact show prints bytes whose digest is not the content id, or a message that holds them or that does not say that the content does not match, or the revision does not stay
	r := &ociregistry.Registry{}
	_, place := startApp(t, r)
	mustAddApp(t, "oci://"+place+":1.2")
	r.Wrong = ociregistry.OtherApp
	refusal := showOfAppRefused(t)
	mustContain(t, "the message", refusal, "does not match", place)
	if strings.Contains(refusal, "annotations") {
		t.Errorf("the message %q prints the bytes", refusal)
	}
}

func TestArtifactAddRefusesAManifestThatDoesNotMatchItsDigest(t *testing.T) {
	// Scenario: A manifest that does not match is refused
	// Fails when: an add by a digest adds a revision although the registry sent other bytes, or its message does not say that the content does not match
	_, place := startApp(t, &ociregistry.Registry{Wrong: ociregistry.OtherApp})
	mustContain(t, "the message", sourceRefused(t, "oci://"+place+"@"+ociregistry.AppDigest), "does not match")
}

func TestArtifactAddRefusesAManifestThatIsTooLarge(t *testing.T) {
	// Scenario: A manifest that is too large is refused
	// Fails when: an add of a manifest of more than 4 MiB adds a revision, or its message does not name the limit
	r := &ociregistry.Registry{}
	_, place := startApp(t, r)
	r.Put("charts/app", "big", ociregistry.Manifest{MediaType: ociregistry.ImageManifest, Content: strings.Repeat(" ", 4<<20) + "{}"})
	mustContain(t, "the message", sourceRefused(t, "oci://"+place+":big"), "4 MiB")
}

func TestArtifactShowNamesARegistryThatIsDown(t *testing.T) {
	// Scenario: A registry that cannot be reached is named
	// Fails when: loom artifact show of an OCI artifact whose registry is down prints something, does not name the registry, or loses the revision
	r := &ociregistry.Registry{}
	_, place := startApp(t, r)
	mustAddApp(t, "oci://"+place+":1.2")
	r.Stop()
	mustContain(t, "the message", showOfAppRefused(t), r.Host)
}

func TestArtifactAddTakesAManifestWithNoLength(t *testing.T) {
	// Scenario: A registry that leaves out the length is read
	// Fails when: an add of a manifest whose answer has no Content-Length is refused
	_, place := startApp(t, &ociregistry.Registry{NoLength: true})
	mustAddApp(t, "oci://"+place+":1.2")
}

func TestArtifactAddRefusesAnOCISourceBeforeAnyCall(t *testing.T) {
	// Scenario: An OCI source with no tag is refused
	// Fails when: an add of an OCI source that is not one thing calls the registry or adds a revision, or its message does not say what is missing
	for _, tc := range []struct {
		name, rest string
		says       []string
	}{
		{"no tag", "/charts/app", []string{"tag", "digest", "missing"}},
		{"a short digest", "/charts/app@" + ociregistry.AppDigest[:20], []string{"digest"}},
		{"a tag and a digest", "/charts/app:1.2@" + ociregistry.AppDigest, []string{"tag", "digest"}},
		{"no repository", "/:1.2", []string{"repository"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			projectEnv(t)
			ociregistry.NoLogins(t)
			o := newOutside(t)
			mustContain(t, "the message", sourceRefused(t, "oci://"+o.host+tc.rest), tc.says...)
			o.mustBeUntouched(t)
		})
	}
}

func TestArtifactAddRefusesAUserNameInAnOCISource(t *testing.T) {
	// Scenario: A user name with no password in an OCI source is refused
	// Fails when: an add of an OCI source with a user name calls the registry or adds a revision, its message does not say that a source holds no login, or the user name reaches the message or the store
	projectEnv(t)
	ociregistry.NoLogins(t)
	o := newOutside(t)
	refusal := sourceRefused(t, "oci://ada-token@"+o.host+"/charts/app:1.2")
	mustContain(t, "the message", refusal, "holds no login")
	if strings.Contains(refusal, "ada-token") {
		t.Errorf("the message %q prints the user name", refusal)
	}
	mustNotBeInTheStore(t, "ada-token")
	o.mustBeUntouched(t)
}

func TestArtifactAddNamesATagThatDoesNotExist(t *testing.T) {
	// Scenario: A tag that does not exist is refused
	// Fails when: an add by a tag that the registry does not have adds a revision or does not ask the registry, or its message does not name the tag and the place
	r := &ociregistry.Registry{}
	_, place := startApp(t, r)
	mustContain(t, "the message", sourceRefused(t, "oci://"+place+":nightly"), "nightly", place)
	if len(r.Calls()) == 0 {
		t.Error("the add did not ask the registry for the tag")
	}
}

func TestArtifactAddOfAManifestWithNoMediaTypeStoresTheGeneralOne(t *testing.T) {
	// Scenario: A manifest with no media type gets the general one
	// Fails when: an add of a manifest is refused because the registry names no media type or a text that is none, or the fact loom.media_type is not application/octet-stream
	for name, sent := range map[string][]string{"none": {}, "a text that is no media type": {"manifest"}} {
		t.Run(name, func(t *testing.T) {
			_, place := startApp(t, &ociregistry.Registry{ContentType: sent})
			mustAddApp(t, "oci://"+place+":1.2")
			if got := factsOf(factsLines(t, "app@1"))["loom.media_type"]; got != "application/octet-stream" {
				t.Errorf("the media type of the revision is %q, want application/octet-stream", got)
			}
		})
	}
}

func TestArtifactAddRefusesAMediaTypeForAnOCIArtifact(t *testing.T) {
	// Scenario: A media type for a pointer is refused
	// Fails when: an add of an OCI artifact with --media-type adds a revision, also with the media type that the manifest has, or its message does not say that a pointer has the media type of its record
	for _, mediaType := range []string{"text/plain", ociregistry.ImageManifest} {
		t.Run(mediaType, func(t *testing.T) {
			_, place := startApp(t, &ociregistry.Registry{})
			refusal := sourceRefused(t, "oci://"+place+":1.2", "--media-type", mediaType)
			mustContain(t, "the message", refusal, "pointer", "media type", "record")
		})
	}
}

// mustHoldNoLogin fails when the text holds a form of the login.
func mustHoldNoLogin(t *testing.T, what, text string, login ociregistry.Login) {
	t.Helper()
	for _, form := range login.Forms() {
		if strings.Contains(text, form) {
			t.Errorf("%s holds the login (%s):\n%s", what, form, text)
		}
	}
}

// mustKeepNoLogin adds the private artifact app and runs each command that
// reads it, and checks that the login is in no output and in no file of the
// store, and that the login files are as they were.
func mustKeepNoLogin(t *testing.T, place string, logins *ociregistry.Logins) {
	t.Helper()
	before := logins.Files(t)
	mustAddApp(t, "oci://"+place+":1.2")
	for _, command := range []string{"show", "facts", "list"} {
		mustHoldNoLogin(t, "the output of loom artifact "+command, loom(t, "artifact", command, "app"), ociregistry.Ada)
	}
	for _, form := range ociregistry.Ada.Forms() {
		mustNotBeInTheStore(t, form)
	}
	after := logins.Files(t)
	if len(after) != len(before) {
		t.Errorf("the folder of the login files holds %d files and folders, want %d as before", len(after), len(before))
	}
	for path, state := range before {
		if after[path] != state {
			t.Errorf("the login file or folder %s changed from %q to %q", path, state, after[path])
		}
	}
}

func TestArtifactAddWithTheLoginOfDockerKeepsNoLogin(t *testing.T) {
	// Scenario: A private registry is read with the login of docker
	// Fails when: an add from a private registry is refused although the file of docker holds the login, a fact, an output or a file of the store holds the login, or a login file changes
	for name, token := range map[string]bool{"the registry takes the login": false, "an address for tokens takes the login": true} {
		t.Run(name, func(t *testing.T) {
			r := &ociregistry.Registry{Login: ociregistry.Ada, Token: token}
			logins, place := startApp(t, r)
			logins.Write(t, ociregistry.DockerConfig, r.Host, ociregistry.Ada)
			mustKeepNoLogin(t, place, logins)
		})
	}
}

func TestArtifactAddWithTheLoginOfPodmanKeepsNoLogin(t *testing.T) {
	// Scenario: A private registry is read with the login of podman
	// Fails when: an add from a private registry is refused although the file of podman holds the login, a fact, an output or a file of the store holds the login, or a login file changes
	for name, token := range map[string]bool{"the registry takes the login": false, "an address for tokens takes the login": true} {
		t.Run(name, func(t *testing.T) {
			r := &ociregistry.Registry{Login: ociregistry.Ada, Token: token}
			logins, place := startApp(t, r)
			logins.Write(t, ociregistry.PodmanRun, r.Host, ociregistry.Ada)
			mustKeepNoLogin(t, place, logins)
		})
	}
}

func TestArtifactAddSaysThatALoginIsNeeded(t *testing.T) {
	// Scenario: A private registry without a login is refused
	// Fails when: an add from a private registry adds a revision although no login file holds a login, or its message does not name the registry and say that a login is needed
	for name, token := range map[string]bool{"the registry takes the login": false, "an address for tokens takes the login": true} {
		t.Run(name, func(t *testing.T) {
			r := &ociregistry.Registry{Login: ociregistry.Ada, Token: token}
			_, place := startApp(t, r)
			mustContain(t, "the message", sourceRefused(t, "oci://"+place+":1.2"), r.Host, "login")
		})
	}
}

// brokenDockerFile writes a login file of docker that ends in the middle of
// the login of Ada, and returns its path.
func brokenDockerFile(t *testing.T, logins *ociregistry.Logins, host string) string {
	t.Helper()
	return logins.WriteText(t, ociregistry.DockerConfig, `{"auths": {"`+host+`": {"username": "ada-login", "password": "ada-password"`)
}

func TestArtifactAddPassesOverABrokenLoginFile(t *testing.T) {
	// Scenario: A login file that cannot be read is passed over
	// Fails when: an add from a private registry is refused because the login file of docker is broken, although the file of podman holds the login
	r := &ociregistry.Registry{Login: ociregistry.Ada}
	logins, place := startApp(t, r)
	brokenDockerFile(t, logins, r.Host)
	logins.Write(t, ociregistry.PodmanRun, r.Host, ociregistry.Ada)
	mustAddApp(t, "oci://"+place+":1.2")
}

func TestArtifactAddNamesABrokenLoginFile(t *testing.T) {
	// Scenario: A login file that cannot be read is named when the login is missing
	// Fails when: an add from a private registry adds a revision although the only login file is broken, or its message does not say that a login is needed, does not name the file, or holds a part of the login in it
	r := &ociregistry.Registry{Login: ociregistry.Ada}
	logins, place := startApp(t, r)
	path := brokenDockerFile(t, logins, r.Host)
	refusal := sourceRefused(t, "oci://"+place+":1.2")
	mustContain(t, "the message", refusal, r.Host, "needs a login", path)
	mustHoldNoLogin(t, "the message", refusal, ociregistry.Ada)
}

func TestArtifactAddPrintsNoLoginThatARegistryRefuses(t *testing.T) {
	// Scenario: A private registry without a login is refused
	// Fails when: a registry refuses the login of a file and repeats it in its answer, and the message or the store holds the user name, the password or the header, or the message does not name the registry
	for name, token := range map[string]bool{"the registry takes the login": false, "an address for tokens takes the login": true} {
		t.Run(name, func(t *testing.T) {
			wrong := ociregistry.Login{User: "eve-login", Password: "eve-password"}
			r := &ociregistry.Registry{Login: ociregistry.Ada, Token: token, Echo: true}
			logins, place := startApp(t, r)
			logins.Write(t, ociregistry.DockerConfig, r.Host, wrong)
			refusal := sourceRefused(t, "oci://"+place+":1.2")
			mustHoldNoLogin(t, "the message", refusal, wrong)
			for _, form := range wrong.Forms() {
				mustNotBeInTheStore(t, form)
			}
			if len(r.Logins()) == 0 {
				t.Errorf("the login of the file did not reach the registry, so nothing was repeated: %s", refusal)
			}
			mustContain(t, "the message", refusal, r.Host)
		})
	}
}
