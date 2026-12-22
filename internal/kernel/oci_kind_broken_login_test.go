package kernel

import (
	"encoding/base64"
	"net/http"
	"os"
	"strings"
	"testing"

	"github.com/emil-jacero/loom-engine/internal/kernel/testdata/ociregistry"
)

// The tests of the storage kind oci for a login file that cannot be read. Each
// broken file holds a part of the login of Ada, which no message may repeat.

// brokenFile is a login file that cannot be read.
type brokenFile struct {
	name string
	text string
	mode os.FileMode
}

// brokenFiles are the ways in which the login file for this host is broken.
func brokenFiles(host string) []brokenFile {
	encoded := base64.StdEncoding.EncodeToString([]byte("ada-login:ada-password"))
	noColon := base64.StdEncoding.EncodeToString([]byte("ada-password"))
	entry := func(auth string) string { return `{"auths": {"` + host + `": {"auth": "` + auth + `"}}}` }
	return []brokenFile{
		{"it ends too soon", `{"auths": {"` + host + `": {"auth": "` + encoded + `"`, 0o600},
		{"it is no JSON", "ada-login:ada-password\n", 0o600},
		{"its logins are a text", `{"auths": "ada-login:ada-password"}`, 0o600},
		{"its login is not encoded", entry("ada-login:ada-password"), 0o600},
		{"its login has no colon", entry(noColon), 0o600},
		{"nobody may read it", entry(encoded), 0},
	}
}

// writeBroken writes the broken file at this place and returns its path.
func writeBroken(t *testing.T, logins *ociregistry.Logins, place string, file brokenFile) string {
	t.Helper()
	if file.mode == 0 && os.Geteuid() == 0 {
		t.Skip("root reads a file of any mode")
	}
	path := logins.WriteText(t, place, file.text)
	if err := os.Chmod(path, file.mode); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestOCIKindPassesOverABrokenLoginFile(t *testing.T) {
	// Scenario: A login file that cannot be read is passed over
	// Fails when: a login file of docker that is broken in any of these ways stops the read, although the file of podman holds the login of the registry
	for i, file := range brokenFiles("") {
		for _, way := range waysToAsk {
			t.Run(file.name+"/"+way.name, func(t *testing.T) {
				r, logins := privateRegistry(t, way.token)
				writeBroken(t, logins, ociregistry.DockerConfig, brokenFiles(r.Host)[i])
				logins.Write(t, ociregistry.PodmanRun, r.Host, ociregistry.Ada)
				mustReadPrivateApp(t, r)
			})
		}
	}
}

func TestOCIKindGoesOnToTheNextLoginFile(t *testing.T) {
	// Scenario: A login file that cannot be read is passed over
	// Fails when: a broken file at any place of docker or podman keeps Loom from the file that comes after it
	for _, tc := range []struct{ broken, next string }{
		{ociregistry.DockerHome, ociregistry.PodmanRun},
		{ociregistry.DockerConfig, ociregistry.PodmanFile},
		{ociregistry.PodmanRun, ociregistry.PodmanConfig},
	} {
		t.Run(tc.broken+" before "+tc.next, func(t *testing.T) {
			r, logins := privateRegistry(t, false)
			writeBroken(t, logins, tc.broken, brokenFiles(r.Host)[0])
			logins.Write(t, tc.next, r.Host, ociregistry.Ada)
			mustReadPrivateApp(t, r)
		})
	}
}

func TestOCIKindReadsAPublicRegistryWithABrokenLoginFile(t *testing.T) {
	// Scenario: A login file that cannot be read is passed over
	// Fails when: a broken login file stops the read of a registry that needs no login
	for name, token := range map[string]bool{"it asks for nothing": false, "it wants a token": true} {
		t.Run(name, func(t *testing.T) {
			logins := ociregistry.NoLogins(t)
			r := &ociregistry.Registry{Token: token}
			r.Put("charts/app", "1.2", ociregistry.Manifest{MediaType: ociregistry.ImageManifest, Content: ociregistry.App})
			r.Start(t)
			writeBroken(t, logins, ociregistry.DockerConfig, brokenFiles(r.Host)[0])
			mustResolveApp(t, r.Host, "1.2")
		})
	}
}

func TestOCIKindNamesABrokenLoginFileWhenTheLoginIsMissing(t *testing.T) {
	// Scenario: A login file that cannot be read is named when the login is missing
	// Fails when: a private registry is read although the only login file is broken, or the message does not say that a login is needed, does not name the file, or holds a part of the login in it
	for i, file := range brokenFiles("") {
		for _, way := range waysToAsk {
			t.Run(file.name+"/"+way.name, func(t *testing.T) {
				r, logins := privateRegistry(t, way.token)
				path := writeBroken(t, logins, ociregistry.DockerConfig, brokenFiles(r.Host)[i])
				for what, message := range map[string]string{
					"the message of Resolve": ociRefused(t, r.Host, "1.2"),
					"the message of Read":    ociReadRefused(t, r.Host, ociregistry.AppDigest),
				} {
					mustSay(t, message, r.Host, "needs a login", path)
					mustHoldNoLogin(t, what, ociregistry.Ada, message)
				}
			})
		}
	}
}

func TestOCIKindNamesEachBrokenLoginFile(t *testing.T) {
	// Scenario: A login file that cannot be read is named when the login is missing
	// Fails when: the message names only one of two broken files, or a broken file of podman is not named
	r, logins := privateRegistry(t, false)
	docker := writeBroken(t, logins, ociregistry.DockerConfig, brokenFiles(r.Host)[0])
	podman := writeBroken(t, logins, ociregistry.PodmanRun, brokenFiles(r.Host)[0])
	mustSay(t, ociRefused(t, r.Host, "1.2"), "needs a login", docker, podman)
}

func TestOCIKindNamesABrokenLoginFileWhenALaterLoginIsRefused(t *testing.T) {
	// Scenario: A login file that cannot be read is named when the login is missing
	// Fails when: the registry refuses the login of podman, and the message does not name the broken file of docker, which can hold the right one
	r, logins := privateRegistry(t, false)
	path := writeBroken(t, logins, ociregistry.DockerConfig, brokenFiles(r.Host)[0])
	logins.Write(t, ociregistry.PodmanRun, r.Host, wrongLogin)
	message := ociRefused(t, r.Host, "1.2")
	mustSay(t, message, r.Host, path)
	mustHoldNoLogin(t, "the message", ociregistry.Ada, message)
	mustHoldNoLogin(t, "the message", wrongLogin, message)
}

func TestOCIKindNamesNoLoginFileThatItCouldRead(t *testing.T) {
	// Scenario: A login file that cannot be read is named when the login is missing
	// Fails when: a file that is in order and holds no login for the registry is named as one that cannot be read
	r, logins := privateRegistry(t, false)
	path := logins.WriteText(t, ociregistry.DockerConfig, `{"auths": {}}`)
	message := ociRefused(t, r.Host, "1.2")
	mustSay(t, message, "needs a login")
	if strings.Contains(message, path) {
		t.Errorf("the message %q names the file %s, which is in order", message, path)
	}
}

// refusalsWithNoQuestion are the ways in which a registry refuses a read
// without a way to log in that Loom knows, so that no login is ever asked for.
var refusalsWithNoQuestion = []struct {
	name      string
	status    int
	challenge string
}{
	{"403", http.StatusForbidden, ""},
	{"401 with no header", http.StatusUnauthorized, ""},
	{"401 with a way that Loom does not know", http.StatusUnauthorized, "Negotiate"},
}

// ociRefusals returns the messages of a resolve and of a read of the app at a
// registry that refuses both.
func ociRefusals(t *testing.T, host string) map[string]string {
	t.Helper()
	return map[string]string{
		"Resolve": ociRefused(t, host, "1.2"),
		"Read":    ociReadRefused(t, host, ociregistry.AppDigest),
	}
}

func TestOCIKindNamesABrokenLoginFileWhenTheRegistryAsksForNoLogin(t *testing.T) {
	// Scenario: A login file that cannot be read is named when the login is missing
	// Fails when: a registry refuses with 403, or with 401 and no way to log in that Loom knows, and the message does not name the broken login file, does not say that a login is needed, or holds a part of the login in the file
	for _, refusal := range refusalsWithNoQuestion {
		for i, file := range brokenFiles("") {
			t.Run(refusal.name+"/"+file.name, func(t *testing.T) {
				logins := ociregistry.NoLogins(t)
				r := (&ociregistry.Registry{Refuse: refusal.status, Challenge: refusal.challenge}).Start(t)
				path := writeBroken(t, logins, ociregistry.DockerConfig, brokenFiles(r.Host)[i])
				for what, message := range ociRefusals(t, r.Host) {
					mustSay(t, message, r.Host, "needs a login", path)
					mustHoldNoLogin(t, "the message of "+what, ociregistry.Ada, message)
				}
			})
		}
	}
}

func TestOCIKindDoesNotDenyALoginThatAFileHolds(t *testing.T) {
	// Scenario: A login file that cannot be read is named when the login is missing
	// Fails when: a registry refuses with 403, or with 401 and no way to log in that Loom knows, and the message says that the files hold no login although one holds it, does not name a broken file before that one, or holds a part of the login
	for _, refusal := range refusalsWithNoQuestion {
		for _, tc := range []struct {
			name, place string
			broken      bool
		}{
			{"the file of docker holds it", ociregistry.DockerConfig, false},
			{"the file of podman holds it", ociregistry.PodmanRun, false},
			{"the file of podman holds it and that of docker is broken", ociregistry.PodmanRun, true},
		} {
			t.Run(refusal.name+"/"+tc.name, func(t *testing.T) {
				logins := ociregistry.NoLogins(t)
				r := (&ociregistry.Registry{Refuse: refusal.status, Challenge: refusal.challenge, Echo: true}).Start(t)
				logins.Write(t, tc.place, r.Host, ociregistry.Ada)
				want := []string{r.Host}
				if tc.broken {
					want = append(want, writeBroken(t, logins, ociregistry.DockerConfig, brokenFiles(r.Host)[0]))
				}
				for what, message := range ociRefusals(t, r.Host) {
					mustSay(t, message, want...)
					if strings.Contains(message, "hold no") {
						t.Errorf("the message of %s says that no file holds a login, and one does: %q", what, message)
					}
					mustHoldNoLogin(t, "the message of "+what, ociregistry.Ada, message)
				}
			})
		}
	}
}
