package bootstrap_test

import (
	"path/filepath"
	"testing"
)

func TestDeploymentChildEnvironmentIgnoresCallerSettings(t *testing.T) {
	home := t.TempDir()
	foreign := t.TempDir()
	t.Setenv("HOME", foreign)
	t.Setenv("XDG_CONFIG_HOME", foreign)
	t.Setenv("MISE_CONFIG_DIR", foreign)
	t.Setenv("DIR_BUN_GLOBAL", foreign)
	t.Setenv("FNOX_CONFIG_DIR", foreign)
	t.Setenv("GITHUB_TOKEN", "test-only-token")
	t.Setenv("BASH_ENV", filepath.Join(foreign, "unexpected.sh"))
	mustWriteFile(t, filepath.Join(foreign, "unexpected.sh"), "exit 97\n", 0o644)

	output := runCommand(t, home, map[string]string{"HOME": home},
		"bash", filepath.Join(repositoryRoot(t), "tests", "testdata", "isolated-environment.sh"))

	if output != "isolated\n" {
		t.Fatal("child did not start in the isolated environment")
	}
}
