package kernel

import (
	"strings"
	"testing"

	"github.com/emil-jacero/loom-engine/internal/kernel/testdata/ociregistry"
)

// The tests of the storage kind oci for a login file with several logins of
// one registry, each for a path in it, as podman keeps them (man
// containers-auth.json). Each test looks at the logins that the registry
// received, not only at the result.

// pathReads is how often a test reads with the same login file. A choice at
// random among the logins of a file cannot be right each time by luck.
const pathReads = 20

// atHost puts the host of a registry in place of HOST in a key of a login
// file.
func atHost(key, host string) string { return strings.Replace(key, "HOST", host, 1) }

// oneRight is a login file with the login of Ada under one key and a wrong
// login under each of the others.
func oneRight(host, right string, others ...string) map[string]ociregistry.Login {
	logins := map[string]ociregistry.Login{atHost(right, host): ociregistry.Ada}
	for _, key := range others {
		logins[atHost(key, host)] = wrongLogin
	}
	return logins
}

// mustReadOnlyWithAda resolves the tag 1.2 of the repository and reads its
// manifest, again and again, and checks that the registry never received the
// wrong login.
func mustReadOnlyWithAda(t *testing.T, r *ociregistry.Registry, repository string) {
	t.Helper()
	src, err := ParseSource("oci://" + r.Host + "/" + repository + ":1.2")
	if err != nil {
		t.Fatal(err)
	}
	for i := range pathReads {
		p, err := OCIKind{}.Resolve(t.Context(), src)
		if err != nil || p.ContentID != ociregistry.AppDigest {
			t.Errorf("Resolve %d gives %+v (%v), want the digest %s", i+1, p, err, ociregistry.AppDigest)
			break
		}
		content, err := OCIKind{}.Read(t.Context(), p.Place, p.ContentID)
		if err != nil || string(content) != ociregistry.App {
			t.Errorf("Read %d gives %q (%v), want %q", i+1, content, err, ociregistry.App)
			break
		}
	}
	mustHoldNoLogin(t, "a call to the registry", wrongLogin, r.Logins()...)
}

func TestOCIKindUsesTheLoginForThePath(t *testing.T) {
	// Scenario: The login for the path of the source is used
	// Fails when: a file holds several logins that fit the source, and Loom sends another one than the longest, such as that of the whole registry or of a shorter path, or sends one for another path
	for _, tc := range []struct {
		name, repository, right string
		others                  []string
	}{
		{"a path above the repository", "charts/app", "HOST/charts", []string{"HOST", "HOST/team-a"}},
		{"the repository itself", "charts/app", "HOST/charts/app", []string{"HOST", "HOST/charts", "HOST/charts/ap", "HOST/charts/app-old"}},
		{"a path between two others", "team/charts/app", "HOST/team/charts", []string{"HOST", "HOST/team", "HOST/team/charts/other", "HOST/charts/app"}},
		{"no login for the whole registry", "charts/app", "HOST/charts", []string{"HOST/team-a", "HOST/chart"}},
		{"an old entry for the whole registry", "charts/app", "HOST/charts", []string{"https://HOST/v1/"}},
	} {
		for _, way := range waysToAsk {
			t.Run(tc.name+"/"+way.name, func(t *testing.T) {
				r, logins := privateRegistry(t, way.token)
				r.Put(tc.repository, "1.2", ociregistry.Manifest{MediaType: ociregistry.ImageManifest, Content: ociregistry.App})
				logins.WriteAll(t, ociregistry.PodmanRun, oneRight(r.Host, tc.right, tc.others...))
				mustReadOnlyWithAda(t, r, tc.repository)
			})
		}
	}
}

func TestOCIKindUsesTheLoginOfTheWholeRegistryWhenNoPathFits(t *testing.T) {
	// Scenario: The login for the path of the source is used
	// Fails when: a file holds the login of the whole registry beside logins for other paths, and Loom sends one of those, or no longer finds the one of the registry
	r, logins := privateRegistry(t, false)
	logins.WriteAll(t, ociregistry.PodmanRun, oneRight(r.Host, "HOST", "HOST/team-a", "HOST/chart", "HOST/charts/app/old"))
	mustReadOnlyWithAda(t, r, "charts/app")
}

// oldEntries are the keys with a scheme that old files of docker hold for a
// whole registry.
var oldEntries = []string{"https://HOST", "https://HOST/", "https://HOST/v1/"}

func TestOCIKindReadsAnOldEntryOfDocker(t *testing.T) {
	// Scenario: A private registry is read with the login of docker
	// Fails when: a key with a scheme, with a path of the registry service after it or none, is no longer taken for the whole registry
	for _, key := range oldEntries {
		t.Run(key, func(t *testing.T) {
			r, logins := privateRegistry(t, false)
			logins.WriteAll(t, ociregistry.DockerConfig, oneRight(r.Host, key))
			mustReadOnlyWithAda(t, r, "charts/app")
		})
	}
}

func TestOCIKindTakesAnOldEntryBeforeOneForAnotherPath(t *testing.T) {
	// Scenario: A login for another path is not sent
	// Fails when: a file holds an old entry with a scheme for the whole registry and a login for another path, and Loom sends the one for the other path
	for _, key := range oldEntries {
		t.Run(key, func(t *testing.T) {
			r, logins := privateRegistry(t, false)
			logins.WriteAll(t, ociregistry.DockerConfig, oneRight(r.Host, key, "HOST/team-a", "HOST/chart"))
			mustReadOnlyWithAda(t, r, "charts/app")
		})
	}
}

func TestOCIKindTakesTheFirstFileWithALoginThatFits(t *testing.T) {
	// Scenario: The login for the path of the source is used
	// Fails when: a login of a later file is taken because it fits more of the source, although the first file holds the login of the whole registry
	r, logins := privateRegistry(t, false)
	logins.WriteAll(t, ociregistry.DockerConfig, oneRight(r.Host, "HOST"))
	logins.WriteAll(t, ociregistry.PodmanRun, map[string]ociregistry.Login{r.Host + "/charts/app": wrongLogin})
	mustReadOnlyWithAda(t, r, "charts/app")
}

func TestOCIKindSendsNoLoginForAnotherPath(t *testing.T) {
	// Scenario: A login for another path is not sent
	// Fails when: the only login of a file is for another path, such as one that starts with the same letters or one below the repository, and Loom sends it, does not say that a login is needed, or names the file as one that it could not read
	for _, key := range []string{
		"HOST/team-a", "HOST/app", "HOST/chart", "HOST/charts/ap", "HOST/charts/app-old", "HOST/charts/app/old",
	} {
		for _, place := range []string{ociregistry.DockerConfig, ociregistry.PodmanRun} {
			for _, way := range waysToAsk {
				t.Run(key+"/"+place+"/"+way.name, func(t *testing.T) {
					r, logins := privateRegistry(t, way.token)
					// The registry would take this login, so a login that is sent opens it.
					path := logins.WriteAll(t, place, oneRight(r.Host, key))
					_, resolveErr := OCIKind{}.Resolve(t.Context(), ociSource(r.Host, "1.2"))
					_, readErr := OCIKind{}.Read(t.Context(), r.Host+"/charts/app", ociregistry.AppDigest)
					if sent := r.Logins(); len(sent) != 0 {
						t.Errorf("the registry received the logins %q, want none", sent)
					}
					for what, err := range map[string]error{"Resolve": resolveErr, "Read": readErr} {
						if err == nil {
							t.Errorf("%s gives no error, want one that says that a login is needed", what)
							continue
						}
						mustSay(t, err.Error(), r.Host, "needs a login")
						if strings.Contains(err.Error(), path) {
							t.Errorf("the message of %s names the file %s, which is in order: %q", what, path, err)
						}
					}
				})
			}
		}
	}
}

func TestOCIKindPassesOverAFileWithALoginForAnotherPath(t *testing.T) {
	// Scenario: A login for another path is not sent
	// Fails when: the file of docker holds only a login for another path, and Loom sends it, or does not go on to the file of podman, which holds one that fits
	for _, right := range []string{"HOST", "HOST/charts", "HOST/charts/app"} {
		t.Run(right, func(t *testing.T) {
			r, logins := privateRegistry(t, false)
			logins.WriteAll(t, ociregistry.DockerConfig, map[string]ociregistry.Login{r.Host + "/team-a": wrongLogin})
			logins.WriteAll(t, ociregistry.PodmanRun, oneRight(r.Host, right))
			mustReadOnlyWithAda(t, r, "charts/app")
		})
	}
}

func TestOCIKindSaysThatALoginForAnotherPathIsNone(t *testing.T) {
	// Scenario: A login for another path is not sent
	// Fails when: a registry refuses with 403, or with 401 and no way to log in that Loom knows, the files hold only a login for another path, and the message does not say that a login is needed, or names the file as one that it could not read
	for _, refusal := range refusalsWithNoQuestion {
		t.Run(refusal.name, func(t *testing.T) {
			logins := ociregistry.NoLogins(t)
			r := (&ociregistry.Registry{Refuse: refusal.status, Challenge: refusal.challenge}).Start(t)
			path := logins.WriteAll(t, ociregistry.PodmanRun, oneRight(r.Host, "HOST/team-a"))
			for what, message := range ociRefusals(t, r.Host) {
				mustSay(t, message, r.Host, "needs a login")
				if strings.Contains(message, path) {
					t.Errorf("the message of %s names the file %s, which is in order: %q", what, path, message)
				}
			}
		})
	}
}

func TestOCIKindDoesNotDenyALoginForThePath(t *testing.T) {
	// Scenario: The login for the path of the source is used
	// Fails when: a registry refuses with 403, or with 401 and no way to log in that Loom knows, and the message says that the files hold no login although one holds a login for the path of the source
	for _, refusal := range refusalsWithNoQuestion {
		t.Run(refusal.name, func(t *testing.T) {
			logins := ociregistry.NoLogins(t)
			r := (&ociregistry.Registry{Refuse: refusal.status, Challenge: refusal.challenge}).Start(t)
			logins.WriteAll(t, ociregistry.PodmanRun, oneRight(r.Host, "HOST/charts"))
			for what, message := range ociRefusals(t, r.Host) {
				if strings.Contains(message, "hold no") {
					t.Errorf("the message of %s says that no file holds a login, and one does: %q", what, message)
				}
			}
		})
	}
}

func TestOCIKindUsesTheLoginForAPathOfDockerHub(t *testing.T) {
	// Scenario: The login for the path of the source is used
	// Fails when: a file holds a login for a path of docker.io, and Loom sends the one of the whole of Docker Hub, by either of its names, or the one for another path
	for _, whole := range []string{"docker.io", "https://index.docker.io/v1/"} {
		t.Run(whole, func(t *testing.T) {
			logins := ociregistry.NoLogins(t)
			p, r := dockerHub(t)
			logins.WriteAll(t, ociregistry.PodmanFile, oneRight("docker.io", "HOST/ada", whole, "HOST/eve", "HOST/ad"))
			if got, want := p.resolve(t, "oci://docker.io/ada/app:1.2"), "pointer: docker.io/ada/app "+ociregistry.AppDigest; got != want {
				t.Errorf("the process printed %q, want %q", got, want)
			}
			mustHoldNoLogin(t, "a call to Docker Hub", wrongLogin, r.Logins()...)
		})
	}
}

func TestOCIKindSendsNoLoginForAnotherPathOfDockerHub(t *testing.T) {
	// Scenario: A login for another path is not sent
	// Fails when: the only login of a file is for another path of docker.io, and Loom sends it to Docker Hub or does not say that a login is needed
	logins := ociregistry.NoLogins(t)
	p, r := dockerHub(t)
	logins.WriteAll(t, ociregistry.PodmanFile, oneRight("docker.io", "HOST/eve"))
	mustSay(t, p.resolve(t, "oci://docker.io/ada/app:1.2"), "refused: ", "docker.io", "needs a login")
	if sent := r.Logins(); len(sent) != 0 {
		t.Errorf("Docker Hub received the logins %q, want none", sent)
	}
}
