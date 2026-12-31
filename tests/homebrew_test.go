package bootstrap_test

import (
	"os"
	"path/filepath"
	"testing"
)

func TestHomebrewUpgradePreservesDeclaredPackages(t *testing.T) {
	repo, home := t.TempDir(), t.TempDir()
	// Load the real macOS task on either OS, away from the checkout and the user's Homebrew.
	config, err := os.ReadFile(filepath.Join(repositoryRoot(t), ".mise", "config.macos.toml"))
	if err != nil {
		t.Fatal(err)
	}
	mustWriteFile(t, filepath.Join(repo, "mise.toml"), string(config), 0o644)
	manifest := filepath.Join(repo, "setup", "homebrew", "Brewfile")
	const declared = "brew \"shared-tool\"\n"
	mustWriteFile(t, manifest, declared, 0o644)

	calls := filepath.Join(home, "brew-calls")
	env := map[string]string{
		"MISE_OFFLINE":        "true",
		"PATH":                filepath.Join(repositoryRoot(t), "tests", "testdata", "homebrew"),
		"BREW_CALLS":          calls,
		"BREW_UPGRADE_STATUS": "0",
	}
	for range 2 {
		runMise(t, repo, home, env, "run", "--skip-tools", "upgrade-brew")
	}
	assertFileContent(t, calls, "upgrade\nupgrade\n")
	assertFileContent(t, manifest, declared)

	env["BREW_UPGRADE_STATUS"] = "1"
	if err := miseCommand(repo, home, env, "run", "--skip-tools", "upgrade-brew").Run(); err == nil {
		t.Fatal("upgrade-brew succeeded after brew upgrade failed")
	}
	assertFileContent(t, calls, "upgrade\nupgrade\nupgrade\n")
	assertFileContent(t, manifest, declared)
}
