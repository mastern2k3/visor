package main

import "testing"

func TestLoopbackAddr(t *testing.T) {
	for addr, want := range map[string]bool{
		"localhost:6060": true,
		"127.0.0.1:6060": true,
		"[::1]:6060":     true,
		":6060":          false,
		"0.0.0.0:6060":   false,
		"10.0.0.5:6060":  false,
		"example.com:80": false,
		"localhost":      false,
	} {
		if got := loopbackAddr(addr); got != want {
			t.Errorf("loopbackAddr(%q) = %v, want %v", addr, got, want)
		}
	}
}

func TestBakeHookScript(t *testing.T) {
	got := string(bakeHookScript([]byte("a\nVISOR_BIN=\"${VISOR_BIN:-visor}\"\nb\n"), "/home/o'k/bin/visor"))
	want := "a\nVISOR_BIN='/home/o'\\''k/bin/visor'\nb\n"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
	if string(bakeHookScript(hookScript, "/x/visor")) == string(hookScript) {
		t.Error("embedded hook script lost its VISOR_BIN line; install would leave it resolving visor from PATH")
	}
}
