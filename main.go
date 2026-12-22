// Command school-crm serves the school records and the web app.
//
// Build it with -tags demo to try it with an invented school. Without the tag
// it has no way to sign in, and it refuses every request for a record.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"time"
)

func main() {
	addr := flag.String("addr", "127.0.0.1:8080", "address to listen on")
	web := flag.String("web", "web/dist", "folder with the built web app")
	flag.Parse()
	if err := run(*addr, *web); err != nil {
		fmt.Fprintln(os.Stderr, "school-crm:", err)
		os.Exit(1)
	}
}

func run(addr, webDir string) error {
	web := os.DirFS(webDir)
	if _, err := fs.Stat(web, "index.html"); err != nil {
		return fmt.Errorf("the web app is not built yet: run \"npm run setup --prefix web\" first (looked in %s)", webDir)
	}
	handler, err := newHandler(addr, web)
	if err != nil {
		return err
	}
	server := &http.Server{
		Addr:              addr,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       time.Minute,
		MaxHeaderBytes:    16 << 10,
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	failed := make(chan error, 1)
	go func() { failed <- server.ListenAndServe() }()
	slog.Info("listening", "url", "http://"+addr)
	select {
	case err := <-failed:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	case <-ctx.Done():
		wait, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		return server.Shutdown(wait)
	}
}
