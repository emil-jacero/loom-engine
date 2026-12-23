package engine

import (
	"io"
	"net"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// A loom process that is killed leaves its folder and its sockets behind until
// the next one starts. What the engine reads for others passes them over.
func TestTheRelayPassesOverTheDoorOfAKilledProcess(t *testing.T) {
	dir, err := os.MkdirTemp("", "loom") // the path of a socket is short
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(dir)
	r := &relay{dir: dir}
	door := func(port int, said string, marks ...string) net.Listener {
		socket := r.socket(port, engineSocket)
		if err := os.MkdirAll(filepath.Dir(socket), 0o700); err != nil {
			t.Fatal(err)
		}
		l, err := net.Listen("unix", socket)
		if err != nil {
			t.Fatal(err)
		}
		for _, mark := range marks {
			write(t, r.socket(port, mark), "")
		}
		go func() {
			for {
				c, err := l.Accept()
				if err != nil {
					return
				}
				io.WriteString(c, said) //nolint:errcheck
				c.Close()
			}
		}()
		return l
	}
	killed := door(20001, "killed", buildingFile)
	killed.(*net.UnixListener).SetUnlinkOnClose(false)
	killed.Close()
	defer door(20002, "idle").Close()
	defer door(20003, "launches", busyFile).Close()

	reads := func() string {
		person, relayed := net.Pipe()
		defer person.Close()
		go lead(relayed, func(net.Conn) ([]string, string) { return r.choose(engineSocket), "" })
		person.SetDeadline(time.Now().Add(5 * time.Second)) //nolint:errcheck
		said := make([]byte, 64)
		n, _ := person.Read(said)
		return string(said[:n])
	}
	if got := reads(); got != "launches" {
		t.Errorf("a read went to %q, want the process that launches", got)
	}
	defer door(20004, "builds", buildingFile).Close()
	if got := reads(); got != "builds" {
		t.Errorf("a read went to %q, want the process that builds", got)
	}
}
