package engine

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// standInDocker is a docker that keeps one container and one volume as files,
// and writes each command that changes something into the file log.
const standInDocker = `#!/bin/sh
cd "$(dirname "$0")" || exit 1
label() { for a; do case "$a" in loom.engine=*) echo "${a#loom.engine=}";; esac; done; }
setup() { for a; do case "$a" in loom.engine.setup=*) echo "${a#loom.engine.setup=}";; esac; done; }
case "$1 $2" in
"ps "*) [ -f container ] && echo id;;
"container inspect") printf '[{"Config":{"Image":"i","Labels":{"loom.engine":"%s","loom.engine.setup":"%s"}},"State":{"Running":%s,"StartedAt":"2026-12-23T10:00:00Z"}}]' "$(cat container)" "$(cat setup)" "$(cat running)";;
"volume ls") [ -f volume ] && echo loom-try;;
"volume inspect") cat volume;;
"volume create") echo "$@" >>log; label "$@" >volume;;
"volume rm") echo "$@" >>log; rm volume;;
"run "*) echo "$@" >>log; label "$@" >container; setup "$@" >setup; echo true >running;;
"start "*) echo "$@" >>log; echo true >running;;
"rm "*) echo "$@" >>log; rm container;;
"exec "*) ;;
*) echo "unknown: $*" >&2; exit 1;;
esac
exit 0
`

// tryEngine is an engine on the stand-in, and a function that returns the
// commands since the last call, each by its first word or two.
func tryEngine(t *testing.T) (Engine, string, func() string) {
	t.Helper()
	bin := t.TempDir()
	write := func(name, text string) {
		if err := os.WriteFile(filepath.Join(bin, name), []byte(text), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	write("docker", standInDocker)
	write("dagger", "#!/bin/sh\necho 'version:     v1.2.3'\n")
	// A path of a socket holds at most 108 bytes, and that of t.TempDir can be long.
	dir, err := os.MkdirTemp("", "loom-e")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(dir) })
	e := Engine{Name: "loom-try", Dir: dir, Docker: filepath.Join(bin, "docker"), Dagger: filepath.Join(bin, "dagger")}
	return e, bin, func() string {
		log, _ := os.ReadFile(filepath.Join(bin, "log"))
		os.Remove(filepath.Join(bin, "log"))
		var did []string
		for line := range strings.Lines(string(log)) {
			f := strings.Fields(line)
			if f[0] == "volume" {
				f[0] += " " + f[1]
			}
			did = append(did, f[0])
		}
		return strings.Join(did, ", ")
	}
}

func TestTheEngineIsMadeOnceAndUsedAgain(t *testing.T) {
	ctx := context.Background()
	e, bin, did := tryEngine(t)
	step := func(what, want string) {
		t.Helper()
		if err := e.Start(ctx); err != nil {
			t.Fatal(err)
		}
		if got := did(); got != want {
			t.Errorf("%s: Loom ran %q, want %q", what, got, want)
		}
	}
	step("the first start", "volume create, run")
	step("the second start", "")
	os.WriteFile(filepath.Join(bin, "running"), []byte("false"), 0o600)
	step("a start after a restart of the computer", "start")
	os.WriteFile(filepath.Join(bin, "dagger"), []byte("#!/bin/sh\necho 'version:     v1.2.4'\n"), 0o755)
	step("a start with a newer dagger", "rm, run")

	s, err := e.Remove(ctx)
	if err != nil || !s.Container || !s.Volume {
		t.Fatalf("Remove gives %+v, %v", s, err)
	}
	if got := did(); got != "rm, volume rm" {
		t.Errorf("Remove ran %q", got)
	}
	if left, _ := os.ReadDir(e.Dir); len(left) != 0 {
		t.Errorf("Remove leaves %v", left)
	}
}

func TestAnEngineOfSomebodyElseIsLeftAlone(t *testing.T) {
	ctx := context.Background()
	for _, thing := range []string{"container", "volume"} {
		e, bin, did := tryEngine(t)
		for _, name := range []string{thing, "setup"} {
			os.WriteFile(filepath.Join(bin, name), []byte("\n"), 0o600) // no label of Loom
		}
		os.WriteFile(filepath.Join(bin, "running"), []byte("true"), 0o600)
		if err := e.Start(ctx); !errors.Is(err, ErrNotOurs) {
			t.Errorf("Start with a foreign %s gives %v", thing, err)
		}
		if _, err := e.Remove(ctx); !errors.Is(err, ErrNotOurs) {
			t.Errorf("Remove with a foreign %s gives %v", thing, err)
		}
		e.Dir = filepath.Join(t.TempDir(), "never-used")
		if _, err := e.Remove(ctx); !errors.Is(err, ErrNotOurs) {
			t.Errorf("Remove with a foreign %s gives %v", thing, err)
		}
		if _, err := os.Stat(e.Dir); !errors.Is(err, os.ErrNotExist) {
			t.Errorf("a refused Remove leaves its folder: %v", err)
		}
		if got := did(); got != "" {
			t.Errorf("Loom ran %q beside a foreign %s", got, thing)
		}
	}
}

func TestAnEngineInUseIsNotRemovedOrMadeAnew(t *testing.T) {
	ctx := context.Background()
	e, bin, did := tryEngine(t)
	if err := e.Start(ctx); err != nil {
		t.Fatal(err)
	}
	did()
	door, _, err := e.newDoor()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.Remove(ctx); err == nil || !strings.Contains(err.Error(), "1 loom process") {
		t.Errorf("Remove with an open door gives %v", err)
	}
	os.WriteFile(filepath.Join(bin, "dagger"), []byte("#!/bin/sh\necho 'version:     v1.2.4'\n"), 0o755)
	if err := e.Start(ctx); err == nil || !strings.Contains(err.Error(), "1 loom process") {
		t.Errorf("Start with a newer dagger and an open door gives %v", err)
	}
	if got := did(); got != "" {
		t.Errorf("Loom ran %q", got)
	}
	door.Close()
	if s, err := e.Status(ctx); err != nil || s.Users != 0 {
		t.Errorf("after Close: %+v, %v", s, err)
	}
}

// A process that was killed leaves its sockets behind.
func TestTheDoorOfAKilledProcessIsCleared(t *testing.T) {
	e, _, _ := tryEngine(t)
	dead, _, err := e.newDoor()
	if err != nil {
		t.Fatal(err)
	}
	dead.Steps.Close()
	dead.Engine.Close()
	dead.Packages.Close()
	dead.notices.Close()
	for len(liveDoors(e.doors())) > 0 { // its server may only just have begun
		time.Sleep(time.Millisecond)
	}
	next, _, err := e.newDoor()
	if err != nil {
		t.Fatal(err)
	}
	defer next.Close()
	if _, err := os.Stat(dead.dir); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("the folder of the dead door is still there: %v", err)
	}
	if live := liveDoors(e.doors()); len(live) != 1 {
		t.Errorf("the live doors are %v", live)
	}
}

func TestReadTry(t *testing.T) {
	ip := func(protocol byte, to [4]byte, rest ...byte) []byte {
		p := make([]byte, 20, 20+len(rest))
		p[0], p[9] = 0x45, protocol
		copy(p[12:], []byte{10, 87, 0, 9})
		copy(p[16:], to[:])
		return append(p, rest...)
	}
	tcp := func(flags byte) []byte { return append([]byte{0, 1, 1, 187, 0, 0, 0, 0, 0, 0, 0, 0, 0x50}, flags) }
	question := func(name string) []byte {
		q := []byte{0, 1, 0, 53, 0, 0, 0, 0 /* the message */, 0, 7, 1, 0, 0, 1, 0, 0, 0, 0, 0, 0}
		for part := range strings.SplitSeq(name, ".") {
			q = append(append(q, byte(len(part))), part...)
		}
		return append(q, 0, 0, 1, 0, 1)
	}
	bridge := [4]byte{10, 87, 0, 1}
	for name, c := range map[string]struct {
		packet []byte
		want   Try
	}{
		"a connection to an address": {ip(6, [4]byte{1, 1, 1, 1}, tcp(2)...), Try{Address: "1.1.1.1:443", Network: "tcp"}},
		"a later packet of one":      {ip(6, [4]byte{1, 1, 1, 1}, tcp(16)...), Try{}},
		"a packet of udp":            {ip(17, [4]byte{8, 8, 8, 8}, 0, 1, 0, 53, 0, 0, 0, 0), Try{Address: "8.8.8.8:53", Network: "udp"}},
		"a ping":                     {ip(1, [4]byte{9, 9, 9, 9}, 8, 0), Try{Address: "9.9.9.9", Network: "icmp"}},
		"a question for a name":      {ip(17, bridge, question("Example.com")...), Try{Name: "example.com"}},
		"a name with a control":      {ip(17, bridge, question("a\x1b.com")...), Try{Name: "a?.com"}},
		"a name inside":              {ip(17, bridge, question("abc.dagger.local")...), Try{}},
		"a multicast":                {ip(17, [4]byte{224, 0, 0, 251}, 0, 1, 20, 233), Try{}},
		"a broken question":          {ip(17, bridge, question("example.com")[:24]...), Try{}},
		"a short packet":             {[]byte{0x45, 0}, Try{}},
		"no packet of a container":   {make([]byte, 40), Try{}},
	} {
		got, ok := readTry(c.packet)
		if got != c.want || ok != (c.want != Try{}) {
			t.Errorf("%s: %+v, %v, want %+v", name, got, ok, c.want)
		}
	}
}
