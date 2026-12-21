package main

import (
	"context"
	"crypto/rand"
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"time"

	"github.com/emil-jacero/loom-engine/internal/kernel"
	"github.com/emil-jacero/loom-engine/internal/view"
)

// viewAddr is the default address of loom view: the loopback address, so
// no other machine reaches the prompts of the store (ADR 0023).
const viewAddr = "127.0.0.1:7420"

// viewUsage is the usage line of loom view.
const viewUsage = "usage: loom view [--addr <host:port>]"

// serveView serves the viewer until ctx ends: loom view. It prints the URL
// of the page once it listens. On an --addr that is not a loopback address
// it makes a new random token, and the URL holds it as ?token=.
func serveView(ctx context.Context, store *kernel.SQLite, args []string, out io.Writer) error {
	fs := flag.NewFlagSet("view", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	addr := fs.String("addr", viewAddr, "the address to listen on, as host:port")
	if err := fs.Parse(args); err != nil {
		return fmt.Errorf("view: %w\n%s", err, viewUsage)
	}
	if fs.NArg() > 0 {
		return fmt.Errorf("view: unexpected argument %q\n%s", fs.Arg(0), viewUsage)
	}
	url := "http://" + *addr + "/"
	var token string
	if !view.IsLoopback(*addr) {
		token = rand.Text()
		url += "?token=" + token
	}
	ln, err := net.Listen("tcp", *addr)
	if err != nil {
		return fmt.Errorf("view: cannot listen on %s: %w", *addr, err)
	}
	srv := &http.Server{
		Handler:           view.Server{Store: store, Workflows: env("LOOM_WORKFLOWS", "workflows"), Addr: *addr, Token: token}.Handler(),
		ReadHeaderTimeout: 10 * time.Second,
		// Each request lives in ctx, so that the stream of a live run ends
		// when loom view stops, and Shutdown waits for no stream.
		BaseContext: func(net.Listener) context.Context { return ctx },
	}
	served := make(chan error, 1)
	go func() { served <- srv.Serve(ln) }()
	fmt.Fprintln(out, url)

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
