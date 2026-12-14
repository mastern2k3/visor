package main

import (
	"log/slog"
	"net"
	"net/http"
	_ "net/http/pprof"
	"os"
)

// startPprof serves net/http/pprof when VISOR_PPROF=localhost:6060 is set,
// e.g. `go tool pprof -seconds 10 http://localhost:6060/debug/pprof/profile`.
// Unset (the default) starts nothing. Called only by the long-lived
// subcommands, so a `visor hook` never tries to listen.
func startPprof() {
	addr := os.Getenv("VISOR_PPROF")
	if addr == "" {
		return
	}
	if !loopbackAddr(addr) {
		slog.Warn("VISOR_PPROF ignored: profiles expose process memory, so only a loopback host is accepted", "addr", addr)
		return
	}
	go func() {
		slog.Warn("pprof server stopped", "addr", addr, "err", http.ListenAndServe(addr, nil))
	}()
}

// loopbackAddr reports whether addr is host:port with a loopback host. An
// empty host (":6060") binds every interface and is refused.
func loopbackAddr(addr string) bool {
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		return false
	}
	if host == "localhost" {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}
