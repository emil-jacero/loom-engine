package kernel

import (
	"slices"
	"strings"
	"testing"

	"github.com/emil-jacero/loom-engine/internal/kernel/testdata/ociregistry"
)

// The tests of the storage kind oci, slice S4 of the change outside-kinds:
// the logins that docker and podman keep. Every login is invented, and every
// login file stands in a temporary folder.

// wrongLogin is a login that no registry of a test takes.
var wrongLogin = ociregistry.Login{User: "eve-login", Password: "eve-password"}

// waysToAsk are the two ways in which a registry asks for a login.
var waysToAsk = []struct {
	name  string
	token bool
}{{"the registry takes the login", false}, {"an address for tokens takes the login", true}}

// privateRegistry starts a registry that needs the login of Ada, and returns
// it with an empty set of login files.
func privateRegistry(t *testing.T, token bool) (*ociregistry.Registry, *ociregistry.Logins) {
	t.Helper()
	logins := ociregistry.NoLogins(t)
	r := &ociregistry.Registry{Login: ociregistry.Ada, Token: token}
	r.Put("charts/app", "1.2", ociregistry.Manifest{MediaType: ociregistry.ImageManifest, Content: ociregistry.App})
	return r.Start(t), logins
}

// mustReadPrivateApp checks that the login file at this place opens the
// registry for a resolve and for a read.
func mustReadPrivateApp(t *testing.T, r *ociregistry.Registry) {
	t.Helper()
	mustResolveApp(t, r.Host, "1.2")
	got, err := OCIKind{}.Read(t.Context(), r.Host+"/charts/app", ociregistry.AppDigest)
	if err != nil || string(got) != ociregistry.App {
		t.Errorf("Read gives %q (%v), want %q", got, err, ociregistry.App)
	}
}

func TestOCIKindReadsWithTheLoginOfDocker(t *testing.T) {
	// Scenario: A private registry is read with the login of docker
	// Fails when: the login in the file of docker, under DOCKER_CONFIG or in the home folder, does not reach the registry or its address for tokens
	for _, place := range []string{ociregistry.DockerConfig, ociregistry.DockerHome} {
		for _, way := range waysToAsk {
			t.Run(place+"/"+way.name, func(t *testing.T) {
				r, logins := privateRegistry(t, way.token)
				logins.Write(t, place, r.Host, ociregistry.Ada)
				mustReadPrivateApp(t, r)
			})
		}
	}
}

func TestOCIKindReadsWithTheLoginOfPodman(t *testing.T) {
	// Scenario: A private registry is read with the login of podman
	// Fails when: the login in a file of podman, at REGISTRY_AUTH_FILE, in the runtime folder or in the config folder, does not reach the registry, or a file of docker with no login for the registry hides it
	for _, place := range []string{ociregistry.PodmanFile, ociregistry.PodmanRun, ociregistry.PodmanConfig, ociregistry.PodmanHome} {
		for _, way := range waysToAsk {
			t.Run(place+"/"+way.name, func(t *testing.T) {
				r, logins := privateRegistry(t, way.token)
				logins.Write(t, ociregistry.DockerConfig, "other.example", wrongLogin)
				logins.Write(t, place, r.Host, ociregistry.Ada)
				mustReadPrivateApp(t, r)
			})
		}
	}
}

func TestOCIKindTakesTheFirstLoginFile(t *testing.T) {
	// Scenario: A private registry is read with the login of docker
	// Fails when: a login file is read before one that stands before it: the file of docker, then REGISTRY_AUTH_FILE, then the runtime folder, then the config folder, and DOCKER_CONFIG in place of the home folder
	for _, tc := range []struct{ first, later string }{
		{ociregistry.DockerConfig, ociregistry.DockerHome},
		{ociregistry.DockerConfig, ociregistry.PodmanFile},
		{ociregistry.DockerHome, ociregistry.PodmanRun},
		{ociregistry.PodmanFile, ociregistry.PodmanRun},
		{ociregistry.PodmanFile, ociregistry.PodmanConfig},
		{ociregistry.PodmanRun, ociregistry.PodmanConfig},
	} {
		t.Run(tc.first+" before "+tc.later, func(t *testing.T) {
			r, logins := privateRegistry(t, false)
			logins.Write(t, tc.later, r.Host, wrongLogin)
			logins.Write(t, tc.first, r.Host, ociregistry.Ada)
			mustReadPrivateApp(t, r)
		})
	}
}

func TestOCIKindSaysThatALoginIsNeeded(t *testing.T) {
	// Scenario: A private registry without a login is refused
	// Fails when: a private registry gives a pointer or a record although no login file holds a login for it, or the message does not name the registry and say that a login is needed
	for _, way := range waysToAsk {
		t.Run(way.name, func(t *testing.T) {
			r, logins := privateRegistry(t, way.token)
			mustSay(t, ociRefused(t, r.Host, "1.2"), r.Host, "login")
			mustSay(t, ociReadRefused(t, r.Host, ociregistry.AppDigest), r.Host, "login")
			logins.Write(t, ociregistry.DockerConfig, "other.example", wrongLogin)
			mustSay(t, ociRefused(t, r.Host, "1.2"), r.Host, "login")
		})
	}
}

// mustHoldNoLogin fails when one of the texts holds a form of the login.
func mustHoldNoLogin(t *testing.T, what string, login ociregistry.Login, texts ...string) {
	t.Helper()
	for _, form := range login.Forms() {
		if i := slices.IndexFunc(texts, func(text string) bool { return strings.Contains(text, form) }); i >= 0 {
			t.Errorf("%s holds the login (%s): %q", what, form, texts[i])
		}
	}
}

func TestOCIKindPrintsNoLoginThatARegistryRefuses(t *testing.T) {
	// Scenario: A private registry without a login is refused
	// Fails when: a registry refuses the login of a file and repeats it in its answer, and the message holds the user name, the password or the header, or does not name the registry
	for _, way := range waysToAsk {
		t.Run(way.name, func(t *testing.T) {
			logins := ociregistry.NoLogins(t)
			r := (&ociregistry.Registry{Login: ociregistry.Ada, Token: way.token, Echo: true}).Start(t)
			logins.Write(t, ociregistry.DockerConfig, r.Host, wrongLogin)
			message := ociRefused(t, r.Host, "1.2")
			mustSay(t, message, r.Host)
			mustHoldNoLogin(t, "the message", wrongLogin, message)
			if len(r.Logins()) == 0 {
				t.Error("the login of the file did not reach the registry, so nothing was repeated")
			}
		})
	}
}

func TestOCIKindSendsALoginToItsRegistryOnly(t *testing.T) {
	// Scenario: A private registry is read with the login of docker
	// Fails when: the login of one registry, in the file of docker or of podman, is sent to another registry, which asks for a login or for none
	for _, tc := range []struct {
		name  string
		place string
		other *ociregistry.Registry
	}{
		{"docker, and a registry that takes the login", ociregistry.DockerConfig, &ociregistry.Registry{Login: wrongLogin}},
		{"docker, and a registry with tokens", ociregistry.DockerConfig, &ociregistry.Registry{Login: wrongLogin, Token: true}},
		{"docker, and a public registry with tokens", ociregistry.DockerConfig, &ociregistry.Registry{Token: true}},
		{"podman, and a registry that takes the login", ociregistry.PodmanFile, &ociregistry.Registry{Login: wrongLogin}},
		{"podman, and a registry with tokens", ociregistry.PodmanFile, &ociregistry.Registry{Login: wrongLogin, Token: true}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r, logins := privateRegistry(t, false)
			logins.Write(t, tc.place, r.Host, ociregistry.Ada)
			other := tc.other.Start(t)
			mustResolveApp(t, r.Host, "1.2")
			ociRefused(t, other.Host, "1.2") // It holds no such tag, or needs its own login.
			if len(other.Calls()) == 0 {
				t.Error("the other registry got no call")
			}
			mustHoldNoLogin(t, "a call to the other registry", ociregistry.Ada, other.Logins()...)
		})
	}
}

func TestOCIKindSendsEachRegistryItsOwnLogin(t *testing.T) {
	// Scenario: A private registry is read with the login of podman
	// Fails when: with a login for one registry in the file of docker and one for another in the file of podman, a registry gets the login of the other
	r, logins := privateRegistry(t, true)
	other := &ociregistry.Registry{Login: ociregistry.Login{User: "bob-login", Password: "bob-password"}, Token: true}
	other.Put("charts/app", "1.2", ociregistry.Manifest{MediaType: ociregistry.ImageManifest, Content: ociregistry.App})
	other.Start(t)
	logins.Write(t, ociregistry.DockerConfig, r.Host, r.Login)
	logins.Write(t, ociregistry.PodmanFile, other.Host, other.Login)
	mustResolveApp(t, r.Host, "1.2")
	mustResolveApp(t, other.Host, "1.2")
	mustHoldNoLogin(t, "a call to the registry of the file of docker", other.Login, r.Logins()...)
	mustHoldNoLogin(t, "a call to the registry of the file of podman", r.Login, other.Logins()...)
}

func TestOCIKindLeavesTheLoginFilesAsTheyAre(t *testing.T) {
	// Scenario: A private registry is read with the login of docker
	// Fails when: a resolve or a read writes, makes or removes a file or a folder where docker and podman keep their logins, with files there and with none
	t.Run("with files", func(t *testing.T) {
		r, logins := privateRegistry(t, true)
		logins.Write(t, ociregistry.DockerConfig, r.Host, ociregistry.Ada)
		logins.Write(t, ociregistry.PodmanFile, r.Host, wrongLogin)
		before := logins.Files(t)
		mustReadPrivateApp(t, r)
		mustBeSameFiles(t, before, logins.Files(t))
	})
	t.Run("with none", func(t *testing.T) {
		r, logins := privateRegistry(t, true)
		before := logins.Files(t)
		ociRefused(t, r.Host, "1.2")
		mustBeSameFiles(t, before, logins.Files(t))
	})
}

func mustBeSameFiles(t *testing.T, before, after map[string]string) {
	t.Helper()
	for path, state := range after {
		if before[path] != state {
			t.Errorf("%s changed from %q to %q", path, before[path], state)
		}
	}
	for path := range before {
		if _, ok := after[path]; !ok {
			t.Errorf("%s is gone", path)
		}
	}
}
