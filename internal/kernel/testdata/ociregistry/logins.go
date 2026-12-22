package ociregistry

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
)

// Logins is a folder for the login files of docker and podman. The files of
// the person who runs the tests are out of reach.
type Logins struct{ root string }

// The places of a login file. Each is the place where docker or podman looks
// for it, under the folder that an environment variable names.
const (
	DockerConfig = "docker/config.json"                // DOCKER_CONFIG names the folder docker
	DockerHome   = "home/.docker/config.json"          // HOME names the folder home
	PodmanFile   = "podman/login.json"                 // REGISTRY_AUTH_FILE names the file
	PodmanRun    = "runtime/containers/auth.json"      // XDG_RUNTIME_DIR names the folder runtime
	PodmanConfig = "config/containers/auth.json"       // XDG_CONFIG_HOME names the folder config
	PodmanHome   = "home/.config/containers/auth.json" // HOME names the folder home
)

// NoLogins points every variable that names a place of a login file at an
// empty temporary folder. DOCKER_CONFIG, REGISTRY_AUTH_FILE and
// XDG_CONFIG_HOME are not set until Write writes a file that needs them, so
// that docker and podman look in the home folder and in the runtime folder,
// which are empty too.
func NoLogins(t testing.TB) *Logins {
	t.Helper()
	l := &Logins{root: t.TempDir()}
	for _, name := range []string{"home", "runtime"} {
		if err := os.Mkdir(filepath.Join(l.root, name), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("HOME", filepath.Join(l.root, "home"))
	t.Setenv("XDG_RUNTIME_DIR", filepath.Join(l.root, "runtime"))
	for _, name := range []string{"DOCKER_CONFIG", "REGISTRY_AUTH_FILE", "XDG_CONFIG_HOME"} {
		t.Setenv(name, "") // It puts the value of the person back after the test.
		os.Unsetenv(name)
	}
	return l
}

// Write writes a login file at one of the places, with this login under this
// key, and sets the variable that names the place.
func (l *Logins) Write(t testing.TB, place, key string, login Login) {
	t.Helper()
	l.WriteAll(t, place, map[string]Login{key: login})
}

// WriteAll writes a login file at one of the places, with each login under its
// key, sets the variable that names the place, and returns the path of the
// file.
func (l *Logins) WriteAll(t testing.TB, place string, logins map[string]Login) string {
	t.Helper()
	type entry struct {
		Auth string `json:"auth"`
	}
	entries := map[string]entry{}
	for key, login := range logins {
		entries[key] = entry{login.basic()}
	}
	text, err := json.MarshalIndent(map[string]any{"auths": entries}, "", "\t")
	if err != nil {
		t.Fatal(err)
	}
	return l.WriteText(t, place, string(text))
}

// WriteText writes a login file with this text at one of the places, sets the
// variable that names the place, and returns the path of the file.
func (l *Logins) WriteText(t testing.TB, place, text string) string {
	t.Helper()
	path := filepath.Join(l.root, place)
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
	switch place {
	case DockerConfig:
		t.Setenv("DOCKER_CONFIG", filepath.Dir(path))
	case PodmanFile:
		t.Setenv("REGISTRY_AUTH_FILE", path)
	case PodmanConfig:
		t.Setenv("XDG_CONFIG_HOME", filepath.Join(l.root, "config"))
	}
	return path
}

// Files returns every file and folder of the logins, with the mode, the time
// of the last write and the content of each file.
func (l *Logins) Files(t testing.TB) map[string]string {
	t.Helper()
	files := map[string]string{}
	err := filepath.WalkDir(l.root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		state := fmt.Sprint(info.Mode(), " ", info.ModTime())
		if !entry.IsDir() {
			content, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			state += "\n" + string(content)
		}
		files[path] = state
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return files
}
