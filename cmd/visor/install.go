package main

import (
	"bytes"
	_ "embed"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

//go:embed install_hook.sh
var hookScript []byte

const settingsSnippet = `{
  "hooks": {
    "SessionStart":     [{"hooks": [{"type": "command", "command": "bash %s SessionStart"}]}],
    "SessionEnd":       [{"hooks": [{"type": "command", "command": "bash %s SessionEnd"}]}],
    "Stop":             [{"hooks": [{"type": "command", "command": "bash %s Stop"}]}],
    "UserPromptSubmit": [{"hooks": [{"type": "command", "command": "bash %s UserPromptSubmit"}]}],
    "Notification": [
      {"matcher": "permission_prompt", "hooks": [{"type": "command", "command": "bash %s Notification --matcher permission_prompt"}]},
      {"matcher": "idle_prompt",       "hooks": [{"type": "command", "command": "bash %s Notification --matcher idle_prompt"}]}
    ]
  }
}
`

// visorBinLine is the wrapper's PATH-resolving default, kept in the repo copy
// so the script still runs straight from a checkout.
const visorBinLine = `VISOR_BIN="${VISOR_BIN:-visor}"`

// bakeHookScript pins the installed wrapper to this binary's absolute path.
// The wrapper runs on every hook event with whatever environment claude was
// launched in, so resolving `visor` from PATH (or honouring $VISOR_BIN) would
// let a project's .envrc choose the program that runs.
func bakeHookScript(script []byte, exe string) []byte {
	quoted := "'" + strings.ReplaceAll(exe, "'", `'\''`) + "'"
	return bytes.Replace(script, []byte(visorBinLine), []byte("VISOR_BIN="+quoted), 1)
}

// runInstall writes the hook wrapper to ~/.local/share/visor/visor-hook.sh
// and prints the snippet the user should merge into ~/.claude/settings.json.
func runInstall(args []string) {
	_ = args
	home, err := os.UserHomeDir()
	if err != nil {
		fmt.Fprintln(os.Stderr, "install:", err)
		os.Exit(1)
	}
	dir := filepath.Join(home, ".local", "share", "visor")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		fmt.Fprintln(os.Stderr, "install:", err)
		os.Exit(1)
	}
	exe, err := os.Executable()
	if err != nil {
		fmt.Fprintln(os.Stderr, "install:", err)
		os.Exit(1)
	}
	dst := filepath.Join(dir, "visor-hook.sh")
	if err := os.WriteFile(dst, bakeHookScript(hookScript, exe), 0o755); err != nil {
		fmt.Fprintln(os.Stderr, "install:", err)
		os.Exit(1)
	}
	fmt.Printf("wrote %s\n\n", dst)
	fmt.Printf("Merge this into ~/.claude/settings.json (under top-level \"hooks\"):\n\n")
	fmt.Printf(settingsSnippet, dst, dst, dst, dst, dst, dst)
}
