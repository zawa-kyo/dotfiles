package bootstrap_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// Use the production task, bootstrap hooks, and mise copy operation in a throwaway checkout.
// Only the network-facing tools and the requested failure are replaced.
type apmFixture struct {
	repo, home, source, runtime, revision string
	env                                   map[string]string
}

func newAPMFixture(t *testing.T) apmFixture {
	t.Helper()
	return newAPMFixtureAt(t, "repo")
}

// checkout is relative to the fixture root; "home" is the user's HOME.
func newAPMFixtureAt(t *testing.T, checkout string) apmFixture {
	t.Helper()
	root := repositoryRoot(t)
	temp, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	home := filepath.Join(temp, "home")
	repo := filepath.Join(temp, checkout)
	for _, path := range []string{"mise.toml", ".mise/tasks/upgrade.toml", "setup/apm-lock.sh", "libexec/log.sh"} {
		data, err := os.ReadFile(filepath.Join(root, path))
		if err != nil {
			t.Fatal(err)
		}
		mustWriteFile(t, filepath.Join(repo, path), string(data), 0o644)
	}
	migration := "setup/migrations"
	if err := os.CopyFS(filepath.Join(repo, migration), os.DirFS(filepath.Join(root, migration))); err != nil {
		t.Fatal(err)
	}
	bin := filepath.Join(root, "tests", "testdata", "apm")
	realMise, err := exec.LookPath("mise")
	if err != nil {
		t.Fatal(err)
	}
	sourceDir := filepath.Join(repo, "dotfiles/ai/apm")
	f := apmFixture{
		repo: repo, home: home, source: filepath.Join(sourceDir, "apm.lock.yaml"),
		runtime: filepath.Join(home, ".apm/apm.lock.yaml"),
		env: map[string]string{
			"PATH": pathWithPrefix(bin), "TEST_REAL_MISE": realMise,
			"TEST_SOURCE_LOCK": filepath.Join(sourceDir, "apm.lock.yaml"), "MISE_OFFLINE": "true",
			"MISE_AUTO_INSTALL": "false", "MISE_AUTO_UPDATE": "false", "APM_HOME": filepath.Join(home, ".apm"),
		},
	}
	for _, name := range []string{"apm.yml", "config.json"} {
		mustWriteFile(t, filepath.Join(sourceDir, name), "{}\n", 0o644)
		mustSymlink(t, filepath.Join(sourceDir, name), filepath.Join(home, ".apm", name))
	}
	mustWriteFile(t, f.source, "old\n", 0o644)
	mustWriteFile(t, f.runtime, "old\n", 0o644)
	mustWriteFile(t, filepath.Join(home, "stages"), "", 0o644)
	gitEnv := map[string]string{"HOME": home, "GIT_CONFIG_NOSYSTEM": "1", "GIT_CONFIG_GLOBAL": os.DevNull}
	runCommand(t, repo, gitEnv, "git", "init", "--quiet")
	runCommand(t, repo, gitEnv, "git", "add", "dotfiles")
	runCommand(t, repo, gitEnv, "git", "-c", "user.name=Test", "-c", "user.email=test@example.invalid", "commit", "-qm", "Initial lock")
	f.revision = strings.TrimSpace(runCommand(t, repo, gitEnv, "git", "rev-parse", "HEAD"))
	return f
}

func (f apmFixture) task(t *testing.T, name, input string, ok bool) string {
	t.Helper()
	cmd := miseCommand(f.repo, f.home, f.env, "run", "--continue-on-error", name)
	cmd.Stdin = strings.NewReader(input)
	out, err := cmd.CombinedOutput()
	if (err == nil) != ok {
		t.Fatalf("%s: expected success=%t, got %v:\n%s", name, ok, err, out)
	}
	return string(out)
}

func TestAPMUpgradeStopsAtTheFirstFailedStage(t *testing.T) {
	for _, test := range []struct{ fault, stages, source, runtime, diagnostic string }{
		{"install", "install\n", "old\n", "old\n", "CLI preparation failed (exit 51)"},
		{"update", "install\nupdate\n", "old\n", "new\n", "update failed (exit 52)"},
		{"edit-during-status", "install\nupdate\n", "concurrent-edit\n", "new\n", "Changed source lock"},
		{"missing", "install\nupdate\n", "old\n", "", "Expected a nonempty, separate runtime lock"},
		{"", "install\nupdate\ncapture\n", "new\n", "new\n", "APM update succeeded"},
	} {
		t.Run("fault="+test.fault, func(t *testing.T) {
			// mise abbreviates display paths for a checkout under HOME.
			f := newAPMFixtureAt(t, "home/dotfiles")
			f.env["FAIL_STAGE"] = test.fault
			out := f.task(t, "upgrade-apm", "", test.fault == "")
			if !strings.Contains(out, test.diagnostic) {
				t.Fatalf("expected %q in:\n%s", test.diagnostic, out)
			}
			assertFileContent(t, filepath.Join(f.home, "stages"), test.stages)
			assertFileContent(t, f.source, test.source)
			if test.fault == "missing" {
				assertPathMissing(t, f.runtime)
			} else {
				assertFileContent(t, f.runtime, test.runtime)
			}
		})
	}
}

func TestAPMRecoveryPreviewsAndCapturesWithoutRerunningUpdate(t *testing.T) {
	f := newAPMFixture(t)
	f.env["FAIL_STAGE"] = "capture"
	notice := f.task(t, "upgrade-apm", "", false)
	if !strings.Contains(notice, "capture failed (exit 53)") {
		t.Fatalf("expected capture failure:\n%s", notice)
	}
	assertFileContent(t, filepath.Join(f.home, "stages"), "install\nupdate\ncapture\n")
	assertFileContent(t, f.source, "old\n")
	assertFileContent(t, f.runtime, "new\n")
	delete(f.env, "FAIL_STAGE")

	// Follow the recovery instructions as a user would, with the revision printed by the task.
	revision := regexp.MustCompile(`\b([0-9a-f]{40}|[0-9a-f]{64})\b`).FindString(notice)
	if revision == "" || !strings.Contains(notice, "mise run capture-apm-lock") {
		t.Fatalf("missing recovery revision or command after capture failure:\n%s", notice)
	}
	f.task(t, "capture-apm-lock", "unknown-revision\ny\n", false)
	declined := f.task(t, "capture-apm-lock", revision+"\nn\n", false)
	preview, _, prompted := strings.Cut(declined, "[y/N]")
	if !prompted || !strings.Contains(preview, "-old") || !strings.Contains(preview, "+new") {
		t.Fatalf("expected the lock diff before the approval prompt:\n%s", declined)
	}
	assertFileContent(t, f.source, "old\n")

	f.task(t, "capture-apm-lock", revision+"\ny\n", true)
	assertFileContent(t, f.source, "new\n")
	assertFileContent(t, filepath.Join(f.home, "stages"), "install\nupdate\ncapture\ncapture\n")
}

func TestAPMRejectsUnexpectedHomeInEitherEnvironment(t *testing.T) {
	for _, origin := range []string{"shell", "home mise APM_HOME", "home mise HOME"} {
		t.Run(origin, func(t *testing.T) {
			f := newAPMFixture(t)
			other := t.TempDir()
			mustWriteFile(t, filepath.Join(other, "apm.lock.yaml"), "unrelated\n", 0o644)
			mustWriteFile(t, filepath.Join(other, ".apm/apm.lock.yaml"), "another HOME\n", 0o644)
			switch origin {
			case "shell":
				f.env["APM_HOME"] = other
			case "home mise APM_HOME":
				f.env["APM_HOME"] = f.home + "/.apm"
				mustWriteFile(t, filepath.Join(f.home, "mise.toml"), "[env]\nAPM_HOME = '"+other+"'\n", 0o644)
			case "home mise HOME":
				delete(f.env, "APM_HOME")
				mustWriteFile(t, filepath.Join(f.home, "mise.toml"), "[env]\nHOME = '"+other+"'\n", 0o644)
			}
			f.env["MISE_TRUSTED_CONFIG_PATHS"] = f.repo + string(os.PathListSeparator) + f.home
			out := f.task(t, "upgrade-apm", "", false)
			if !strings.Contains(out, "APM_HOME must be") {
				t.Fatalf("wrong failure: %s", out)
			}
			f.task(t, "capture-apm-lock", f.revision+"\ny\n", false)
			assertFileContent(t, filepath.Join(f.home, "stages"), "")
			assertFileContent(t, f.source, "old\n")
			assertFileContent(t, f.runtime, "old\n")
			assertFileContent(t, filepath.Join(other, "apm.lock.yaml"), "unrelated\n")
			assertFileContent(t, filepath.Join(other, ".apm/apm.lock.yaml"), "another HOME\n")
			assertPathMissing(t, filepath.Join(other, "stages"))
		})
	}
}

func TestAPMProtectsDivergedLockOnUpgradeAndTargetedApply(t *testing.T) {
	f := newAPMFixture(t)
	mustWriteFile(t, f.runtime, "not yet captured\n", 0o644)
	f.task(t, "upgrade-apm", "", false)
	for _, target := range []string{"~/.apm/apm.lock.yaml", "~/.gitconfig"} {
		out, err := dotfilesCommand(f.repo, f.home, f.env, "apply", target, "--yes").CombinedOutput()
		if err == nil || !strings.Contains(string(out), f.source) || !strings.Contains(string(out), f.runtime) {
			t.Fatalf("expected protected lock diagnostic applying %s: %v\n%s", target, err, out)
		}
		assertFileContent(t, f.runtime, "not yet captured\n")
	}
	assertFileContent(t, f.source, "old\n")
	assertFileContent(t, filepath.Join(f.home, "stages"), "")
}

func TestAPMWillNotCaptureThroughAnUnexpectedMiseMapping(t *testing.T) {
	f := newAPMFixture(t)
	other := filepath.Join(f.repo, "other.lock")
	mustWriteFile(t, other, "unrelated\n", 0o644)
	config := filepath.Join(f.repo, "mise.toml")
	data, err := os.ReadFile(config)
	if err != nil {
		t.Fatal(err)
	}
	mustWriteFile(t, config, strings.Replace(string(data), `source = "dotfiles/ai/apm/apm.lock.yaml"`, `source = "other.lock"`, 1), 0o644)
	f.task(t, "upgrade-apm", "", false)
	f.task(t, "capture-apm-lock", f.revision+"\ny\n", false)
	assertFileContent(t, filepath.Join(f.home, "stages"), "")
	assertFileContent(t, other, "unrelated\n")
	assertFileContent(t, f.source, "old\n")
}

func TestAPMRejectsForeignDeploymentBeforeUpdating(t *testing.T) {
	for _, name := range []string{"apm.yml", "config.json", "apm.lock.yaml"} {
		t.Run(name, func(t *testing.T) {
			f := newAPMFixture(t)
			path := filepath.Join(f.home, ".apm", name)
			if err := os.Remove(path); err != nil {
				t.Fatal(err)
			}
			other := filepath.Join(t.TempDir(), name)
			mustWriteFile(t, other, "user-owned\n", 0o644)
			mustSymlink(t, other, path)
			f.task(t, "upgrade-apm", "", false)
			assertFileContent(t, filepath.Join(f.home, "stages"), "")
			assertFileContent(t, f.source, "old\n")
			assertFileContent(t, other, "user-owned\n")
		})
	}
}

func TestAPMCaptureNeverImportsAnUnreviewedRuntimeChange(t *testing.T) {
	f := newAPMFixture(t)
	mustWriteFile(t, f.runtime, "new\n", 0o644)
	f.env["FAIL_STAGE"] = "edit-reviewed-lock"
	out := f.task(t, "capture-apm-lock", f.revision+"\ny\n", false)
	if !strings.Contains(out, "Runtime lock changed during review") {
		t.Fatalf("unexpected diagnostic: %s", out)
	}
	assertFileContent(t, f.source, "old\n")
	assertFileContent(t, f.runtime, "unreviewed\n")
	assertFileContent(t, filepath.Join(f.home, "stages"), "")
}

func TestAPMCaptureProtectsUncommittedGitLockModeChange(t *testing.T) {
	f := newAPMFixture(t)
	if err := os.Chmod(f.source, 0o755); err != nil {
		t.Fatal(err)
	}
	mustWriteFile(t, f.runtime, "new\n", 0o644)
	f.task(t, "capture-apm-lock", f.revision+"\ny\n", false)
	assertFileContent(t, f.source, "old\n")
	info, err := os.Stat(f.source)
	if err != nil || info.Mode().Perm() != 0o755 {
		t.Fatalf("Git lock mode was not preserved: %v, %v", info, err)
	}
	assertFileContent(t, filepath.Join(f.home, "stages"), "")
}
