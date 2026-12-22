package main

import (
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/emil-jacero/loom-engine/internal/kernel"
)

// abandonLine is the usage line of loom abandon.
const abandonLine = `usage: loom abandon <run> [--reason "<text>"]`

// abandon ends an open run for good at the request of the person on the
// command line: loom abandon <run> [--reason "<text>"]. The reason flag may
// come before or after the run, as the flags of loom answer do, and as
// --reason=<text> too. Who asked is always the command line. It prints
// "<run>: abandoned at <state>". The refusals of the store, an unknown or an
// ended run, are its errors.
func abandon(store *kernel.SQLite, args []string, out io.Writer) error {
	var pos []string
	reason := ""
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "--reason" || arg == "-reason":
			if i+1 >= len(args) {
				return errors.New(abandonLine)
			}
			i++
			reason = args[i]
		case strings.HasPrefix(arg, "--reason=") || strings.HasPrefix(arg, "-reason="):
			reason = arg[strings.Index(arg, "=")+1:]
		case strings.HasPrefix(arg, "-"):
			return errors.New(abandonLine)
		default:
			pos = append(pos, arg)
		}
	}
	if len(pos) != 1 {
		return errors.New(abandonLine)
	}
	status, err := store.Abandon(pos[0], kernel.ByCLI, reason)
	if err != nil {
		return err
	}
	r, _, err := store.Get(pos[0])
	if err != nil {
		return err
	}
	fmt.Fprintf(out, "%s: %s at %s\n", r.ID, status, r.State)
	return nil
}
