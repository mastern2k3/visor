package main

import (
	"log/slog"
	"net/http"
	_ "net/http/pprof"
	"os"
)

// VISOR_PPROF=localhost:6060 serves net/http/pprof for any long-lived
// subcommand, e.g. `go tool pprof -seconds 10 http://localhost:6060/debug/pprof/profile`.
// Unset (the default) starts nothing.
func init() {
	addr := os.Getenv("VISOR_PPROF")
	if addr == "" {
		return
	}
	go func() {
		slog.Warn("pprof server stopped", "addr", addr, "err", http.ListenAndServe(addr, nil))
	}()
}
