package kernel

import (
	"os"
	"strconv"
	"strings"
)

// sessionMemory reads the memory of the processes of one session. git leads a
// session of its own, and each program that it starts is in it, at any depth,
// also one whose parent is gone. Only a program that makes a session of its
// own leaves it, as a program does that goes on by itself after git.
type sessionMemory struct {
	session int
	// others are the processes of the last look that are not in the session.
	// A process cannot join a session later, so they are not read again.
	others map[string]bool
}

// bytes is the sum of the resident memory of the processes of the session, so
// a shared page counts once for each process. A process that ends during the
// look is no error. A system with no /proc gives zero.
func (m *sessionMemory) bytes() (sum int64) {
	proc, err := os.Open("/proc")
	if err != nil {
		return 0
	}
	defer proc.Close()
	// A list that breaks off still names processes to count.
	names, _ := proc.Readdirnames(-1)
	others := make(map[string]bool, len(names))
	for _, name := range names {
		if name[0] < '0' || name[0] > '9' {
			continue
		}
		if m.others[name] {
			others[name] = true
			continue
		}
		stat, err := os.ReadFile("/proc/" + name + "/stat")
		if err != nil {
			continue
		}
		// The name of the program is in brackets and can hold any byte. After
		// it, the fourth field is the session and the 22nd the resident pages.
		fields := strings.Fields(string(stat[strings.LastIndexByte(string(stat), ')')+1:]))
		if len(fields) < 22 {
			continue
		}
		if session, err := strconv.Atoi(fields[3]); err != nil || session != m.session {
			others[name] = true
			continue
		}
		pages, _ := strconv.ParseInt(fields[21], 10, 64)
		sum += pages * int64(os.Getpagesize())
	}
	m.others = others
	return sum
}
