//go:build integration

package kernel

import (
	"fmt"
	"os"
	"path/filepath"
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
	if err := os.WriteFile(filepath.Join(dir, "docker-credential-loomtest"), []byte(text), 0o755); err != nil {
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
