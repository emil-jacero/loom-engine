package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"time"

	"github.com/emil-jacero/loom-engine/internal/kernel"
	"github.com/emil-jacero/loom-engine/internal/view"
)

// viewAddr is the address of loom view: the loopback address only, so no
// other machine reaches the prompts of the store (ADR 0023).
const viewAddr = "127.0.0.1:7420"

// serveView serves the viewer until ctx ends: loom view. It prints the URL
// of the page once it listens.
func serveView(ctx context.Context, store *kernel.SQLite, args []string, out io.Writer) error {
	fs := flag.NewFlagSet("view", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	if err := fs.Parse(args); err != nil {
		return fmt.Errorf("view: %w\nusage: loom view", err)
	}
	if fs.NArg() > 0 {
		return fmt.Errorf("view: unexpected argument %q\nusage: loom view", fs.Arg(0))
	}
	ln, err := net.Listen("tcp", viewAddr)
	if err != nil {
		return fmt.Errorf("view: cannot listen on %s: %w", viewAddr, err)
	}
	srv := &http.Server{
		Handler:           view.Server{Store: store, Workflows: env("LOOM_WORKFLOWS", "workflows"), Addr: viewAddr}.Handler(),
		ReadHeaderTimeout: 10 * time.Second,
	}
	served := make(chan error, 1)
	go func() { served <- srv.Serve(ln) }()
	fmt.Fprintf(out, "http://%s/\n", viewAddr)

	select {
	case err := <-served:
		return fmt.Errorf("view: %w", err)
	case <-ctx.Done():
	}
	shut, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(shut); err != nil {
		// A request that is still open after the wait is cut.
		srv.Close()
	}
	return nil
}
