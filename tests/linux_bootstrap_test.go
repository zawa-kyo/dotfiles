package bootstrap_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestLinuxBootstrap(t *testing.T) {
	script := filepath.Join(repositoryRoot(t), "setup", "bootstrap-linux.sh")
	for _, test := range []struct {
		name   string
		origin string
		answer string
		want   string
	}{
		{"approve", "https://github.com/zawa-kyo/dotfiles.git", "y", "trust\nbootstrap dotfiles apply --dry-run\nbootstrap --yes\n"},
		{"decline", "git@github.com:zawa-kyo/dotfiles.git", "n", "trust\nbootstrap dotfiles apply --dry-run\n"},
		{"unexpected origin", "https://example.com/other/dotfiles.git", "y", ""},
	} {
		t.Run(test.name, func(t *testing.T) {
			home := t.TempDir()
			bin := filepath.Join(home, "bin")
			ghqRoot := filepath.Join(home, "Git", "ghq")
			checkout := filepath.Join(ghqRoot, "github.com", "zawa-kyo", "dotfiles")
			mustWriteFile(t, filepath.Join(bin, "uname"), "#!/bin/sh\nprintf 'Linux\\n'\n", 0o755)
			mustWriteFile(t, filepath.Join(bin, "curl"), "#!/bin/sh\nexit 1\n", 0o755)
			mustWriteFile(t, filepath.Join(bin, "ghq"), `#!/bin/sh
set -eu
[ "$GHQ_ROOT" = "$HOME/Git/ghq" ]
[ "$*" = 'get https://github.com/zawa-kyo/dotfiles' ]
`, 0o755)
			mustWriteFile(t, filepath.Join(home, ".local", "bin", "mise"), `#!/bin/sh
set -eu
if [ "$1" = -C ]; then
  shift 5
  GHQ_ROOT="$HOME/other" exec "$@"
fi
[ "$(command -v mise)" = "$HOME/.local/bin/mise" ]
printf '%s\n' "$*" >> "$HOME/mise.log"
`, 0o755)
			for _, tool := range []string{"git", "env"} {
				path, err := exec.LookPath(tool)
				if err != nil {
					t.Fatal(err)
				}
				mustSymlink(t, path, filepath.Join(bin, tool))
			}
			env := replaceEnvironment(os.Environ(), map[string]string{
				"HOME": home, "PATH": bin, "GIT_CONFIG_NOSYSTEM": "1",
			})
			for _, args := range [][]string{
				{"init", "--quiet", checkout},
				{"-C", checkout, "remote", "add", "origin", test.origin},
			} {
				command := exec.Command("git", args...)
				command.Env = env
				if output, err := command.CombinedOutput(); err != nil {
					t.Fatalf("git %v: %v\n%s", args, err, output)
				}
			}
			command := exec.Command("bash", script)
			command.Env = env
			command.Stdin = strings.NewReader(test.answer + "\n")
			output, err := command.CombinedOutput()
			logPath := filepath.Join(home, "mise.log")
			if test.want == "" {
				if err == nil || !strings.Contains(string(output), "Expected the origin") {
					t.Fatalf("expected origin rejection: %v\n%s", err, output)
				}
				if _, err := os.Stat(logPath); !os.IsNotExist(err) {
					t.Fatalf("expected rejection before mise trust, log stat: %v", err)
				}
				return
			}
			if err != nil {
				t.Fatalf("run bootstrap: %v\n%s", err, output)
			}
			assertFileContent(t, logPath, test.want)
		})
	}
}
