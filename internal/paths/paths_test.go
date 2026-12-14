package paths

import (
	"os"
	"strings"
	"testing"
)

func TestSocketNeverFallsBackToTmp(t *testing.T) {
	t.Setenv("VISOR_SOCK", "")
	t.Setenv("XDG_RUNTIME_DIR", "")
	t.Setenv("XDG_STATE_HOME", "/home/u/.local/state")
	got := Socket()
	if strings.HasPrefix(got, os.TempDir()) {
		t.Fatalf("Socket() = %q, under the shared temp dir", got)
	}
	if want := "/home/u/.local/state/visor/visor.sock"; got != want {
		t.Fatalf("Socket() = %q, want %q", got, want)
	}
}
