package kernel

import (
	"encoding/base64"
	"encoding/json"
	"strings"
	"testing"

	"github.com/emil-jacero/loom-engine/internal/kernel/testdata/ociregistry"
)

// The tests of the storage kind oci for the entry of a login file that
// decides, as podman 6.2.0 chooses it: an empty entry, and the names of Docker
// Hub. Each test looks at the logins that the registry received.

// oldHub is the name under which docker keeps the login of Docker Hub.
const oldHub = "https://index.docker.io/v1/"

// noLogin stands for an empty entry of a login file.
var noLogin = ociregistry.Login{}

// loginText is the text of a login file with these entries and with these
// other settings, such as credHelpers. Each HOST in a key stands for the host.
func loginText(t *testing.T, host string, entries map[string]ociregistry.Login, settings map[string]any) string {
	t.Helper()
	auths := map[string]map[string]string{}
	for key, login := range entries {
		entry := map[string]string{}
		if login != noLogin {
			entry["auth"] = base64.StdEncoding.EncodeToString([]byte(login.User + ":" + login.Password))
		}
		auths[atHost(key, host)] = entry
	}
	file := map[string]any{"auths": auths}
	for name, value := range settings {
		file[name] = value
	}
	text, err := json.Marshal(file)
	if err != nil {
		t.Fatal(err)
	}
	return string(text)
}

// mustNeedALogin checks that the registry refuses a resolve and a read of the
// app, that it received no login, and that the message says that a login is
// needed and does not name the login file, which is in order.
func mustNeedALogin(t *testing.T, r *ociregistry.Registry, path string) {
	t.Helper()
	for what, message := range ociRefusals(t, r.Host) {
		mustSay(t, message, r.Host, "needs a login")
		if strings.Contains(message, path) {
			t.Errorf("the message of %s names the file %s, which is in order: %q", what, path, message)
		}
	}
	if sent := r.Logins(); len(sent) != 0 {
		t.Errorf("the registry received the logins %q, want none", sent)
	}
}

// mustReadHubOnlyWithAda resolves the app of Docker Hub and checks that Docker
// Hub never received the wrong login.
func mustReadHubOnlyWithAda(t *testing.T, p *proxy, r *ociregistry.Registry) {
	t.Helper()
	if got, want := p.resolve(t, "oci://docker.io/ada/app:1.2"), "pointer: docker.io/ada/app "+ociregistry.AppDigest; got != want {
		t.Errorf("the process printed %q, want %q", got, want)
	}
	mustHoldNoLogin(t, "a call to Docker Hub", wrongLogin, r.Logins()...)
}

// mustNeedALoginForHub checks that the app of Docker Hub is refused, that the
// message says that a login is needed, and that Docker Hub received no login.
func mustNeedALoginForHub(t *testing.T, p *proxy, r *ociregistry.Registry) {
	t.Helper()
	mustSay(t, p.resolve(t, "oci://docker.io/ada/app:1.2"), "refused: ", "docker.io", "needs a login")
	if sent := r.Logins(); len(sent) != 0 {
		t.Errorf("Docker Hub received the logins %q, want none", sent)
	}
}

// endedByAnEmptyEntry are files of a registry in which an empty entry fits the
// repository charts/app best, and another entry holds a login that fits too.
var endedByAnEmptyEntry = []struct{ name, empty, held string }{
	{"the repository, and a login for the registry", "HOST/charts/app", "HOST"},
	{"the repository, and a login for the path above it", "HOST/charts/app", "HOST/charts"},
	{"a path above the repository, and a login for the registry", "HOST/charts", "HOST"},
	{"a path above the repository, and an old entry", "HOST/charts", "https://HOST/v1/"},
	{"the registry, and an old entry", "HOST", "https://HOST/v1/"},
}

func TestOCIKindTakesNoLoginBesideAnEmptyEntry(t *testing.T) {
	// Scenario: An empty entry for the path ends the search in that file
	// Fails when: the entry that fits the source best holds no login, and Loom sends the login of an entry that fits less, or does not say that a login is needed
	for _, tc := range endedByAnEmptyEntry {
		for _, way := range waysToAsk {
			t.Run(tc.name+"/"+way.name, func(t *testing.T) {
				r, logins := privateRegistry(t, way.token)
				// The registry would take this login, so a login that is sent opens it.
				path := logins.WriteText(t, ociregistry.PodmanRun, loginText(t, r.Host,
					map[string]ociregistry.Login{tc.empty: noLogin, tc.held: ociregistry.Ada}, nil))
				mustNeedALogin(t, r, path)
			})
		}
	}
}

func TestOCIKindGoesOnToTheNextFileAfterAnEmptyEntry(t *testing.T) {
	// Scenario: An empty entry for the path ends the search in that file
	// Fails when: the entry that fits best in the first file holds no login, and Loom sends another login of that file, or stops there and does not use the login of the next file
	for _, tc := range endedByAnEmptyEntry {
		t.Run(tc.name, func(t *testing.T) {
			r, logins := privateRegistry(t, false)
			logins.WriteText(t, ociregistry.DockerConfig, loginText(t, r.Host,
				map[string]ociregistry.Login{tc.empty: noLogin, tc.held: wrongLogin}, nil))
			logins.WriteAll(t, ociregistry.PodmanRun, oneRight(r.Host, "HOST"))
			mustReadOnlyWithAda(t, r, "charts/app")
		})
	}
}

func TestOCIKindPassesOverAnEmptyEntryThatDoesNotFitBest(t *testing.T) {
	// Scenario: The login for the path of the source is used
	// Fails when: an empty entry for another path, or one that fits less than an entry with a login, ends the search in the file
	for _, tc := range []struct{ name, empty, held string }{
		{"another path", "HOST/team-a", "HOST"},
		{"a path that starts with the same letters", "HOST/chart", "HOST"},
		{"a path below the repository", "HOST/charts/app/old", "HOST"},
		{"another path, and an old entry", "HOST/team-a", "https://HOST/v1/"},
		{"the registry, and a login for the path", "HOST", "HOST/charts"},
		{"a path above the repository, and a login for the repository", "HOST/charts", "HOST/charts/app"},
		{"an old entry, and a login for the registry", "https://HOST/v1/", "HOST"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r, logins := privateRegistry(t, false)
			logins.WriteText(t, ociregistry.PodmanRun, loginText(t, r.Host,
				map[string]ociregistry.Login{tc.empty: noLogin, tc.held: ociregistry.Ada}, nil))
			mustReadOnlyWithAda(t, r, "charts/app")
		})
	}
}

func TestOCIKindTakesTheRegistryBeforeAnOldEntry(t *testing.T) {
	// Scenario: The login for the path of the source is used
	// Fails when: a file holds a login under the name of the registry and one under an old key with a scheme, and Loom sends the one under the old key
	r, logins := privateRegistry(t, false)
	logins.WriteAll(t, ociregistry.DockerConfig, oneRight(r.Host, "HOST", oldEntries...))
	mustReadOnlyWithAda(t, r, "charts/app")
}

// olderHubNames are the names of Docker Hub in a login file beside docker.io.
var olderHubNames = []string{oldHub, "index.docker.io", "registry-1.docker.io", "https://docker.io", "https://docker.io/v1/"}

func TestOCIKindTakesDockerIOBeforeAnOlderName(t *testing.T) {
	// Scenario: The login under docker.io is used before the one under an older name
	// Fails when: a file holds a login under docker.io and one under an older name of Docker Hub, and Loom sends the one under the older name
	for _, older := range olderHubNames {
		for _, place := range []string{ociregistry.DockerConfig, ociregistry.PodmanFile} {
			t.Run(older+"/"+place, func(t *testing.T) {
				logins := ociregistry.NoLogins(t)
				p, r := dockerHub(t)
				logins.WriteAll(t, place, map[string]ociregistry.Login{"docker.io": ociregistry.Ada, older: wrongLogin})
				mustReadHubOnlyWithAda(t, p, r)
			})
		}
	}
}

func TestOCIKindTakesAnOlderNameOfDockerHub(t *testing.T) {
	// Scenario: The login under docker.io is used before the one under an older name
	// Fails when: a file has no entry under docker.io that fits the source, and the login under an older name of Docker Hub is not used, or the one for another path of docker.io is sent
	for _, older := range olderHubNames {
		for name, others := range map[string][]string{"alone": nil, "beside another path of docker.io": {"docker.io/eve"}} {
			t.Run(older+"/"+name, func(t *testing.T) {
				logins := ociregistry.NoLogins(t)
				p, r := dockerHub(t)
				logins.WriteAll(t, ociregistry.PodmanFile, oneRight("docker.io", older, others...))
				mustReadHubOnlyWithAda(t, p, r)
			})
		}
	}
}

func TestOCIKindSendsNoLoginForAPathOfAnOlderHubName(t *testing.T) {
	// Scenario: A login for another path is not sent
	// Fails when: the only login of a file is for another path under an older name of Docker Hub, and Loom sends it because the host is the same
	for _, key := range []string{"index.docker.io/eve", "registry-1.docker.io/eve"} {
		t.Run(key, func(t *testing.T) {
			logins := ociregistry.NoLogins(t)
			p, r := dockerHub(t)
			logins.Write(t, ociregistry.PodmanFile, key, ociregistry.Ada)
			mustNeedALoginForHub(t, p, r)
		})
	}
}

// hubEndedByAnEmptyEntry are files in which an empty entry under docker.io
// fits ada/app best, and another entry holds a login for Docker Hub.
var hubEndedByAnEmptyEntry = []struct{ empty, held string }{
	{"docker.io", oldHub},
	{"docker.io", "index.docker.io"},
	{"docker.io/ada", oldHub},
	{"docker.io/ada", "docker.io"},
	{"docker.io/ada/app", "docker.io"},
}

func TestOCIKindTakesNoLoginOfDockerHubBesideAnEmptyEntry(t *testing.T) {
	// Scenario: An empty entry for the path ends the search in that file
	// Fails when: the entry under docker.io that fits best holds no login, and Loom sends the login under an older name of Docker Hub or the one for the whole of docker.io
	for _, tc := range hubEndedByAnEmptyEntry {
		t.Run(tc.empty+" before "+tc.held, func(t *testing.T) {
			logins := ociregistry.NoLogins(t)
			p, r := dockerHub(t)
			logins.WriteText(t, ociregistry.PodmanFile, loginText(t, "",
				map[string]ociregistry.Login{tc.empty: noLogin, tc.held: ociregistry.Ada}, nil))
			mustNeedALoginForHub(t, p, r)
		})
	}
}

func TestOCIKindGoesOnToTheNextFileAfterAnEmptyEntryOfDockerHub(t *testing.T) {
	// Scenario: An empty entry for the path ends the search in that file
	// Fails when: the entry under docker.io that fits best in the file of docker holds no login, and Loom sends another login of that file, or does not use the login in the file of podman
	for _, tc := range hubEndedByAnEmptyEntry {
		t.Run(tc.empty+" before "+tc.held, func(t *testing.T) {
			logins := ociregistry.NoLogins(t)
			p, r := dockerHub(t)
			logins.WriteText(t, ociregistry.DockerConfig, loginText(t, "",
				map[string]ociregistry.Login{tc.empty: noLogin, tc.held: wrongLogin}, nil))
			logins.Write(t, ociregistry.PodmanFile, "docker.io", ociregistry.Ada)
			mustReadHubOnlyWithAda(t, p, r)
		})
	}
}

// endedByAnEmptyOldEntry are files with nothing under the name of the
// registry, in which the first old entry is empty and a later one holds a
// login. The names of Docker Hub have a fixed order, and the keys with a
// scheme are sorted.
var endedByAnEmptyOldEntry = []struct {
	empty, held string
	hub         bool
}{
	{oldHub, "index.docker.io", true},
	{"index.docker.io", "registry-1.docker.io", true},
	// By the alphabet, https://docker.io would come before the first two.
	{oldHub, "https://docker.io", true},
	{"index.docker.io", "https://docker.io", true},
	{"https://HOST/", "https://HOST/v1/", false},
}

func TestOCIKindTakesNoLoginAfterAnEmptyOldEntry(t *testing.T) {
	// Scenario: An empty entry for the path ends the search in that file
	// Fails when: a file holds nothing under the name of the registry, the first of its old entries holds no login, and Loom sends the login of a later old entry, or does not say that a login is needed
	for _, tc := range endedByAnEmptyOldEntry {
		t.Run(tc.empty+" before "+tc.held, func(t *testing.T) {
			entries := map[string]ociregistry.Login{tc.empty: noLogin, tc.held: ociregistry.Ada}
			if tc.hub {
				logins := ociregistry.NoLogins(t)
				p, r := dockerHub(t)
				logins.WriteText(t, ociregistry.PodmanFile, loginText(t, "", entries, nil))
				mustNeedALoginForHub(t, p, r)
				return
			}
			r, logins := privateRegistry(t, false)
			path := logins.WriteText(t, ociregistry.PodmanRun, loginText(t, r.Host, entries, nil))
			mustNeedALogin(t, r, path)
		})
	}
}

func TestOCIKindGoesOnToTheNextFileAfterAnEmptyOldEntry(t *testing.T) {
	// Scenario: An empty entry for the path ends the search in that file
	// Fails when: the first of the old entries in the file of docker holds no login, and Loom sends the login of a later old entry of that file, or does not use the login in the file of podman
	for _, tc := range endedByAnEmptyOldEntry {
		t.Run(tc.empty+" before "+tc.held, func(t *testing.T) {
			entries := map[string]ociregistry.Login{tc.empty: noLogin, tc.held: wrongLogin}
			if tc.hub {
				logins := ociregistry.NoLogins(t)
				p, r := dockerHub(t)
				logins.WriteText(t, ociregistry.DockerConfig, loginText(t, "", entries, nil))
				logins.Write(t, ociregistry.PodmanFile, "docker.io", ociregistry.Ada)
				mustReadHubOnlyWithAda(t, p, r)
				return
			}
			r, logins := privateRegistry(t, false)
			logins.WriteText(t, ociregistry.DockerConfig, loginText(t, r.Host, entries, nil))
			logins.WriteAll(t, ociregistry.PodmanRun, oneRight(r.Host, "HOST"))
			mustReadOnlyWithAda(t, r, "charts/app")
		})
	}
}
