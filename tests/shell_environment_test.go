package bootstrap_test

import (
	"bytes"
	"context"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

// Interactive Bash activates managed tools; the CLI also works without an rc file.
func TestBashMiseEnvironment(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("Linux Bash login contract")
	}
	home := t.TempDir()
	mise, err := exec.LookPath("mise")
	if err != nil {
		t.Fatal(err)
	}
	mustSymlink(t, mise, filepath.Join(home, ".local/bin/mise"))
	mustSymlink(t, filepath.Join(repositoryRoot(t), "dotfiles/tools/mise/conf.d/env.toml"), filepath.Join(home, ".config/mise/conf.d/env.toml"))

	// Reuse the installed Node as a local mise tool; no network or tool cache is needed.
	node, err := exec.LookPath("node")
	if err != nil {
		t.Fatal(err)
	}
	mustSymlink(t, node, filepath.Join(home, "node-tool/bin/node"))
	mustWriteFile(t, filepath.Join(home, ".config/mise/config.toml"), "[tools]\nnode = \"path:{{env.HOME}}/node-tool\"\n", 0o644)
	mustSymlink(t, filepath.Join(repositoryRoot(t), "dotfiles/shell/terminal/bashrc.bash"), filepath.Join(home, ".bashrc"))
	mustWriteFile(t, filepath.Join(home, ".bash_profile"), `[[ $- == *i* ]] && . "$HOME/.bashrc"`, 0o644)
	mustSymlink(t, filepath.Join(repositoryRoot(t), "tests/testdata/shell/check-node"), filepath.Join(home, "check-node"))

	for _, tc := range []struct{ name, option, input string }{
		{"interactive login", "-il", "/bin/sh \"$HOME/check-node\"\nexit $?\n"},
		{"interactive non-login", "-i", "/bin/sh \"$HOME/check-node\"\nexit $?\n"},
		{"non-interactive without rc", "-s", `exec "$HOME/.local/bin/mise" exec -- /bin/sh "$HOME/check-node"`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
			defer cancel()
			cmd := exec.CommandContext(ctx, "/bin/bash", tc.option)
			cmd.Dir = home
			cmd.Env = testEnvironment(home, map[string]string{"PATH": "/usr/bin:/bin", "SHELL": "/bin/bash", "MISE_OFFLINE": "true"})
			cmd.Stdin = strings.NewReader(tc.input)
			var stderr bytes.Buffer
			cmd.Stderr = &stderr
			out, err := cmd.Output()
			if err != nil {
				t.Fatalf("Bash session: %v\n%s", err, &stderr)
			}
			if got, want := strings.TrimSpace(string(out)), filepath.Join(home, "Documents/todotxt"); got != want {
				t.Fatalf("managed Node printed %q; want DIR_TODO_NOTES %q", got, want)
			}
		})
	}
}

// :! and :terminal must both use the default shell, not a hard-coded zsh.
func TestNeovimExternalShell(t *testing.T) {
	cases := map[string]string{"without SHELL, external commands still work": ""}
	if runtime.GOOS == "darwin" {
		cases["macOS Zsh"] = "/bin/zsh"
	} else {
		cases["Linux Bash without zsh on PATH"] = "/bin/bash"
	}
	for name, shell := range cases {
		t.Run(name, func(t *testing.T) {
			home := t.TempDir()
			bin := filepath.Join(home, "bin")
			mustSymlink(t, "/bin/sh", filepath.Join(bin, "sh"))

			ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
			defer cancel()
			cmd := exec.CommandContext(ctx, "nvim", "--headless", "-u", "NONE", "-i", "NONE", "-l", "tests/testdata/shell/neovim.lua")
			cmd.Dir = repositoryRoot(t)
			env := map[string]string{"PATH": bin, "TERM": "xterm-256color"}
			if shell != "" {
				env["SHELL"] = shell
			}
			cmd.Env = testEnvironment(home, env)
			if out, err := cmd.CombinedOutput(); err != nil {
				t.Fatalf("Neovim shell check: %v\n%s", err, out)
			}
			assertFileContent(t, filepath.Join(home, "command.out"), "command-ok")
			assertFileContent(t, filepath.Join(home, "terminal.out"), "terminal-ok")
		})
	}
}
