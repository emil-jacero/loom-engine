package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"strings"
	"time"
	"unicode"

	"github.com/emil-jacero/loom-engine/internal/kernel"
)

const callsUsage = "usage: loom calls [--last 20]"

// calls lists the calls to the outside of callers that are no step, such as
// the check of an automation, the newest last: loom calls. They belong to no
// run, so loom status does not show them.
func calls(store *kernel.SQLite, args []string, out io.Writer) error {
	fs := flag.NewFlagSet("calls", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	last := fs.Int("last", 20, "how many calls to list")
	if err := fs.Parse(args); err != nil {
		return fmt.Errorf("calls: %w\n%s", err, callsUsage)
	}
	if fs.NArg() > 0 || *last < 1 {
		return errors.New(callsUsage)
	}
	entries, err := store.OutsideCalls(*last)
	if err != nil {
		return err
	}
	for _, e := range entries {
		c, err := kernel.ReadOutsideCall(e)
		if err != nil {
			return err
		}
		by := c.Actor.Kind + " " + c.Actor.Name
		if c.Actor.For != nil {
			by += " for " + c.Actor.For.Kind + " " + c.Actor.For.Name
		}
		when := e.Time
		if t, err := time.Parse(time.RFC3339Nano, e.Time); err == nil {
			when = t.Local().Format("2006-01-02 15:04:05")
		}
		if c.Outcome == "" {
			c.Outcome = "no end"
			c.Reason = "it may have gone out, and what came of it is not recorded"
		}
		fmt.Fprintf(out, "%s\n", oneLine(fmt.Sprintf("%s  %s  %s: %s", when, c.Call, by, c)))
	}
	return nil
}

// oneLine takes out what would begin a new line or steer the terminal, because
// a program wrote a part of the text.
func oneLine(text string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || unicode.Is(unicode.Bidi_Control, r) {
			return unicode.ReplacementChar
		}
		return r
	}, text)
}
