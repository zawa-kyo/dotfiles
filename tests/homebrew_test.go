package bootstrap_test

import (
	"os"
	"path/filepath"
	"testing"
)

func TestHomebrewUpgradePreservesDeclaredPackages(t *testing.T) {
	// Load the real macOS task on either OS, away from the checkout and the user's Homebrew.
	config, err := os.ReadFile(filepath.Join(repositoryRoot(t), ".mise", "config.macos.toml"))
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ name, status string }{
		{"successful upgrade", "0"},
		{"failed upgrade", "1"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo, home := t.TempDir(), t.TempDir()
			mustWriteFile(t, filepath.Join(repo, "mise.toml"), string(config), 0o644)
			manifest := filepath.Join(repo, "setup", "homebrew", "Brewfile")
			const declared = "brew \"shared-tool\"\n"
			mustWriteFile(t, manifest, declared, 0o644)

			calls := filepath.Join(home, "brew-calls")
			env := map[string]string{
				"MISE_OFFLINE":        "true",
				"PATH":                filepath.Join(repositoryRoot(t), "tests", "testdata", "homebrew"),
				"BREW_CALLS":          calls,
				"BREW_UPGRADE_STATUS": tc.status,
			}
			out, err := miseCommand(repo, home, env, "run", "--skip-tools", "upgrade-brew").CombinedOutput()

			if (err == nil) != (tc.status == "0") {
				t.Fatalf("upgrade-brew with brew exit %s: %v\n%s", tc.status, err, out)
			}
			assertFileContent(t, calls, "upgrade\n")
			assertFileContent(t, manifest, declared)
		})
	}
}
