//go:build integration

package kernel

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/emil-jacero/loom-engine/internal/kernel/testdata/ociregistry"
)

// The integration tests of the storage kind oci for a credential helper, the
// program docker-credential-<name> that keeps logins for docker and podman. A
// stand-in for it runs, so no helper of this computer is asked.

// loginHelper puts a stand-in for the credential helper "loomtest" first on
// the PATH. It gives the login of Ada for this host only, and answers for any
// other name as the real helpers do. It returns the path of its log, with a
// line for each call: the action and the name that it was asked for.
func loginHelper(t *testing.T, host string) string {
	t.Helper()
	return namedLoginHelper(t, "loomtest", host)
}

// namedLoginHelper is loginHelper for a stand-in with another name, for a
// file that names more than one.
func namedLoginHelper(t *testing.T, name, host string) string {
	t.Helper()
	dir := t.TempDir()
	log := filepath.Join(dir, "asked.log")
	text := fmt.Sprintf(`#!/bin/sh
name=$(cat)
echo "$1 $name" >> '%s'
if [ "$name" != '%s' ]; then
	echo "credentials not found in native keychain"
	exit 1
fi
echo '{"ServerURL": "%[2]s", "Username": "%[3]s", "Secret": "%[4]s"}'
`, log, host, ociregistry.Ada.User, ociregistry.Ada.Password)
	if err := os.WriteFile(filepath.Join(dir, "docker-credential-"+name), []byte(text), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	return log
}

func TestOCIKindAsksACredentialHelperForTheRegistryOnly(t *testing.T) {
	// Scenario: A private registry is read with the login of docker
	// Fails when: a credential helper that a login file names is not asked any more, or is asked for a path of the registry and not for its name only
	for _, tc := range []struct{ name, text string }{
		{"a helper for the registry", `{"credHelpers": {"HOST": "loomtest"}}`},
		{"a helper for every registry", `{"credsStore": "loomtest"}`},
		// docker keeps an empty entry for each registry that a helper holds.
		{"a helper and an empty entry", `{"auths": {"HOST": {}}, "credsStore": "loomtest"}`},
	} {
		for _, place := range []string{ociregistry.DockerConfig, ociregistry.PodmanRun} {
			t.Run(tc.name+"/"+place, func(t *testing.T) {
				r, logins := privateRegistry(t, false)
				log := loginHelper(t, r.Host)
				logins.WriteText(t, place, atHost(tc.text, r.Host))
				mustReadPrivateApp(t, r)
				asked, err := os.ReadFile(log)
				if err != nil {
					t.Fatalf("the helper was not asked: %v", err)
				}
				for line := range strings.Lines(string(asked)) {
					if got, want := strings.TrimSpace(line), "get "+r.Host; got != want {
						t.Errorf("the helper was asked %q, want %q", got, want)
					}
				}
			})
		}
	}
}

// mustBeAsked checks that the stand-in for the credential helper was asked for
// these names, each at least once and in this order, and for no other name.
// With no names, it checks that the helper was not asked.
func mustBeAsked(t *testing.T, log string, names ...string) {
	t.Helper()
	text, err := os.ReadFile(log)
	if err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	// A read asks again for each call, so a name counts once.
	var got, want []string
	for line := range strings.Lines(string(text)) {
		if line = strings.TrimSpace(line); !slices.Contains(got, line) {
			got = append(got, line)
		}
	}
	for _, name := range names {
		want = append(want, "get "+name)
	}
	if !slices.Equal(got, want) {
		t.Errorf("the helper was asked %q, want %q", got, want)
	}
}

// helperFor are the settings of a login file that names the stand-in as the
// credential helper for one registry.
func helperFor(registry string) map[string]any {
	return map[string]any{"credHelpers": map[string]string{registry: "loomtest"}}
}

// besideAHelper are the keys of a login that fits charts/app, in a file that
// names a credential helper for the registry.
var besideAHelper = []string{"HOST/charts/app", "HOST/charts", "HOST", "https://HOST/v1/"}

func TestOCIKindAsksOnlyTheHelperForTheRegistry(t *testing.T) {
	// Scenario: Only the helper for the registry is asked
	// Fails when: a file names a credential helper for the registry and holds a login that fits the source, such as one for its path, and Loom sends that login, or does not ask the helper for the registry
	for _, key := range besideAHelper {
		t.Run(key, func(t *testing.T) {
			r, logins := privateRegistry(t, false)
			log := loginHelper(t, r.Host)
			logins.WriteText(t, ociregistry.PodmanRun, loginText(t, r.Host,
				map[string]ociregistry.Login{key: wrongLogin}, helperFor(r.Host)))
			mustReadPrivateApp(t, r)
			mustHoldNoLogin(t, "a call to the registry", wrongLogin, r.Logins()...)
			mustBeAsked(t, log, r.Host)
		})
	}
}

func TestOCIKindTakesNoLoginBesideAHelperThatHasNone(t *testing.T) {
	// Scenario: Only the helper for the registry is asked
	// Fails when: the credential helper for the registry has no login, and Loom sends the login that the same file holds, or does not say that a login is needed
	for _, key := range besideAHelper {
		t.Run(key, func(t *testing.T) {
			r, logins := privateRegistry(t, false)
			log := loginHelper(t, "other.example")
			path := logins.WriteText(t, ociregistry.PodmanRun, loginText(t, r.Host,
				map[string]ociregistry.Login{key: ociregistry.Ada}, helperFor(r.Host)))
			mustNeedALogin(t, r, path)
			mustBeAsked(t, log, r.Host)
		})
	}
}

// besideAHubHelper are the keys of a login that fits ada/app of Docker Hub, in
// a file that names a credential helper for docker.io.
var besideAHubHelper = []string{oldHub, "index.docker.io", "docker.io", "docker.io/ada"}

func TestOCIKindAsksOnlyTheHelperForDockerIO(t *testing.T) {
	// Scenario: Only the helper for the registry is asked
	// Fails when: a file names a credential helper for docker.io and holds a login for Docker Hub, such as one under an older name, and Loom sends that login, or does not ask the helper for docker.io only
	for _, key := range besideAHubHelper {
		t.Run(key, func(t *testing.T) {
			logins := ociregistry.NoLogins(t)
			p, r := dockerHub(t)
			log := loginHelper(t, "docker.io")
			logins.WriteText(t, ociregistry.PodmanFile, loginText(t, "",
				map[string]ociregistry.Login{key: wrongLogin}, helperFor("docker.io")))
			mustReadHubOnlyWithAda(t, p, r)
			mustBeAsked(t, log, "docker.io")
		})
	}
}

func TestOCIKindTakesNoLoginOfDockerHubBesideAHelperThatHasNone(t *testing.T) {
	// Scenario: Only the helper for the registry is asked
	// Fails when: the credential helper for docker.io has no login, and Loom sends the login that the same file holds for Docker Hub, such as one under an older name
	for _, key := range besideAHubHelper {
		t.Run(key, func(t *testing.T) {
			logins := ociregistry.NoLogins(t)
			p, r := dockerHub(t)
			log := loginHelper(t, "other.example")
			logins.WriteText(t, ociregistry.PodmanFile, loginText(t, "",
				map[string]ociregistry.Login{key: ociregistry.Ada}, helperFor("docker.io")))
			mustNeedALoginForHub(t, p, r)
			mustBeAsked(t, log, "docker.io")
		})
	}
}

func TestOCIKindTakesDockerIOBeforeAHelperForTheOlderName(t *testing.T) {
	// Scenario: The login under docker.io is used before the one under an older name
	// Fails when: a file names a credential helper for https://index.docker.io/v1/ and holds a login under docker.io that fits the source, and Loom asks the helper or does not send that login
	for _, key := range []string{"docker.io", "docker.io/ada"} {
		t.Run(key, func(t *testing.T) {
			logins := ociregistry.NoLogins(t)
			p, r := dockerHub(t)
			log := loginHelper(t, oldHub)
			logins.WriteText(t, ociregistry.PodmanFile, loginText(t, "",
				map[string]ociregistry.Login{key: ociregistry.Ada}, helperFor(oldHub)))
			mustReadHubOnlyWithAda(t, p, r)
			mustBeAsked(t, log)
		})
	}
}

func TestOCIKindAsksTheHelperForTheOlderNameOfDockerHub(t *testing.T) {
	// Scenario: Only the helper for the registry is asked
	// Fails when: a file names a credential helper for https://index.docker.io/v1/ and has no entry under docker.io, and Loom does not ask the helper for that name, or sends the login that the file holds under it
	for name, entries := range map[string]map[string]ociregistry.Login{
		"only the helper":                 nil,
		"a login under the same old name": {oldHub: wrongLogin},
	} {
		t.Run(name, func(t *testing.T) {
			logins := ociregistry.NoLogins(t)
			p, r := dockerHub(t)
			log := loginHelper(t, oldHub)
			logins.WriteText(t, ociregistry.DockerConfig, loginText(t, "", entries, helperFor(oldHub)))
			mustReadHubOnlyWithAda(t, p, r)
			mustBeAsked(t, log, oldHub)
		})
	}
}

func TestOCIKindAsksTheHelperForEveryRegistryForDockerIOFirst(t *testing.T) {
	// Scenario: The login under docker.io is used before the one under an older name
	// Fails when: a credential helper for every registry has the login of Docker Hub under docker.io, and Loom asks it for an older name first
	logins := ociregistry.NoLogins(t)
	p, r := dockerHub(t)
	log := loginHelper(t, "docker.io")
	logins.WriteText(t, ociregistry.PodmanFile, loginText(t, "", nil, map[string]any{"credsStore": "loomtest"}))
	mustReadHubOnlyWithAda(t, p, r)
	mustBeAsked(t, log, "docker.io")
}

func TestOCIKindAsksTheHelperForEveryRegistryForTheOlderNameToo(t *testing.T) {
	// Scenario: A helper for every registry is asked for both names of Docker Hub
	// Fails when: a credential helper for every registry has the login of Docker Hub under https://index.docker.io/v1/ only, where docker keeps it, and Loom does not ask for docker.io and then for that name
	for name, entries := range map[string]map[string]ociregistry.Login{
		"no entry": nil,
		// docker keeps an empty entry for each registry that a helper holds.
		"an empty entry": {oldHub: noLogin},
	} {
		t.Run(name, func(t *testing.T) {
			logins := ociregistry.NoLogins(t)
			p, r := dockerHub(t)
			log := loginHelper(t, oldHub)
			logins.WriteText(t, ociregistry.DockerConfig, loginText(t, "", entries, map[string]any{"credsStore": "loomtest"}))
			mustReadHubOnlyWithAda(t, p, r)
			mustBeAsked(t, log, "docker.io", oldHub)
		})
	}
}

func TestOCIKindTakesNoLoginBesideAHelperForTheOlderNameThatHasNone(t *testing.T) {
	// Scenario: Only the helper for the registry is asked
	// Fails when: a file names a credential helper for https://index.docker.io/v1/ and has no entry under docker.io, the helper has no login, and Loom sends the login that the file holds under an older name, or asks the helper for another name
	for _, key := range []string{oldHub, "index.docker.io"} {
		t.Run(key, func(t *testing.T) {
			logins := ociregistry.NoLogins(t)
			p, r := dockerHub(t)
			log := loginHelper(t, "other.example")
			logins.WriteText(t, ociregistry.DockerConfig, loginText(t, "",
				map[string]ociregistry.Login{key: ociregistry.Ada}, helperFor(oldHub)))
			mustNeedALoginForHub(t, p, r)
			mustBeAsked(t, log, oldHub)
		})
	}
}

// twoHelpers are the settings of a login file that names the stand-in
// "loomtest" for these registries, and the stand-in "loomall" for every
// registry.
func twoHelpers(registries ...string) map[string]any {
	named := map[string]string{}
	for _, registry := range registries {
		named[registry] = "loomtest"
	}
	return map[string]any{"credHelpers": named, "credsStore": "loomall"}
}

func TestOCIKindAsksTheHelperForTheOlderNameAndNotTheOneForEveryRegistry(t *testing.T) {
	// Scenario: The helper for an older name comes before the helper for every registry
	// Fails when: a file names a credential helper for https://index.docker.io/v1/ and another one for every registry, and holds nothing under docker.io, and Loom asks the one for every registry, or does not ask the other one
	for name, entries := range map[string]map[string]ociregistry.Login{
		"no entry": nil,
		// docker keeps an empty entry for each registry that a helper holds.
		"an empty entry": {oldHub: noLogin},
	} {
		for _, held := range []bool{true, false} {
			t.Run(fmt.Sprintf("%s/the helper has a login: %t", name, held), func(t *testing.T) {
				logins := ociregistry.NoLogins(t)
				p, r := dockerHub(t)
				host := oldHub
				if !held {
					host = "other.example"
				}
				log := loginHelper(t, host)
				// This one has the login of Docker Hub, so asking it opens the app.
				every := namedLoginHelper(t, "loomall", "docker.io")
				logins.WriteText(t, ociregistry.DockerConfig, loginText(t, "", entries, twoHelpers(oldHub)))
				if held {
					mustReadHubOnlyWithAda(t, p, r)
				} else {
					mustNeedALoginForHub(t, p, r)
				}
				mustBeAsked(t, log, oldHub)
				mustBeAsked(t, every)
			})
		}
	}
}

func TestOCIKindTakesDockerIOBeforeBothHelpers(t *testing.T) {
	// Scenario: The login under docker.io is used before the one under an older name
	// Fails when: a file names a credential helper for https://index.docker.io/v1/ and another one for every registry, and Loom asks one of them for a name although the file names a helper for docker.io or holds a login for a path of it that fits
	t.Run("a helper for docker.io", func(t *testing.T) {
		logins := ociregistry.NoLogins(t)
		p, r := dockerHub(t)
		log := loginHelper(t, "docker.io")
		every := namedLoginHelper(t, "loomall", "docker.io")
		logins.WriteText(t, ociregistry.DockerConfig, loginText(t, "", nil, twoHelpers("docker.io", oldHub)))
		mustReadHubOnlyWithAda(t, p, r)
		mustBeAsked(t, log, "docker.io")
		mustBeAsked(t, every)
	})
	t.Run("a login for a path of docker.io", func(t *testing.T) {
		logins := ociregistry.NoLogins(t)
		p, r := dockerHub(t)
		log := loginHelper(t, oldHub)
		every := namedLoginHelper(t, "loomall", "docker.io")
		logins.WriteText(t, ociregistry.DockerConfig, loginText(t, "",
			map[string]ociregistry.Login{"docker.io/ada": ociregistry.Ada}, twoHelpers(oldHub)))
		mustReadHubOnlyWithAda(t, p, r)
		mustBeAsked(t, log)
		mustBeAsked(t, every)
	})
}
