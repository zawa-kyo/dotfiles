package bootstrap_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

type apmMigration struct {
	repo, home, legacy, target string
}

func newAPMMigration(t *testing.T) apmMigration {
	t.Helper()
	repo, home := t.TempDir(), t.TempDir()
	return apmMigration{repo: repo, home: home, legacy: filepath.Join(repo, "packages", "apm", "apm_modules"), target: filepath.Join(home, ".apm", "apm_modules")}
}

func (f apmMigration) run(t *testing.T, env map[string]string, wantErrorPaths ...string) {
	t.Helper()
	settings := migrationEnvironment(f.home)
	for k, v := range env {
		settings[k] = v
	}
	cmd := exec.Command("bash", filepath.Join(repositoryRoot(t), miseBootstrapMigration), f.repo)
	cmd.Env = testEnvironment(f.home, settings)
	output, err := cmd.CombinedOutput()
	if len(wantErrorPaths) == 0 {
		if err != nil {
			t.Fatalf("migration failed: %v\n%s", err, output)
		}
		return
	}
	if err == nil {
		t.Fatalf("migration succeeded in an unresolved state:\n%s", output)
	}
	for _, path := range wantErrorPaths {
		if !strings.Contains(string(output), path) {
			t.Errorf("missing recovery path %q in:\n%s", path, output)
		}
	}
}

func TestAPMMigrationMovesDataFromLegacyLayouts(t *testing.T) {
	for _, layout := range []string{"packages/apm", "config/ai/apm"} {
		t.Run(layout, func(t *testing.T) {
			f := newAPMMigration(t)
			source := filepath.Join(f.repo, layout, "apm_modules")
			mustWriteFile(t, filepath.Join(source, "sample"), "cached", 0o644)
			mustSymlink(t, filepath.Dir(source), filepath.Dir(f.target))

			f.run(t, nil)

			assertFileContent(t, filepath.Join(f.target, "sample"), "cached")
			assertPathMissing(t, source)
		})
	}
}

func TestAPMMigrationResumesAfterFailedMove(t *testing.T) {
	f := newAPMMigration(t)
	mustWriteFile(t, filepath.Join(f.legacy, "sample"), "cached", 0o644)
	mustSymlink(t, filepath.Dir(f.legacy), filepath.Dir(f.target))

	realMV, err := exec.LookPath("mv")
	if err != nil {
		t.Fatal(err)
	}
	fakeBin := t.TempDir()
	stub, err := os.ReadFile(filepath.Join("testdata", "apm", "fail-first-move.sh"))
	if err != nil {
		t.Fatal(err)
	}
	mustWriteFile(t, filepath.Join(fakeBin, "mv"), string(stub), 0o755)
	env := map[string]string{
		"PATH": pathWithPrefix(fakeBin), "REAL_MV": realMV,
		"FAIL_SOURCE": f.legacy, "FAIL_DEST": f.target, "FAIL_ONCE": filepath.Join(fakeBin, "failed"),
	}

	f.run(t, env, f.legacy, f.target)
	assertRegularFile(t, env["FAIL_ONCE"])
	assertFileContent(t, filepath.Join(f.legacy, "sample"), "cached")
	assertPathMissing(t, f.target)

	for range 2 {
		f.run(t, env)
		assertFileContent(t, filepath.Join(f.target, "sample"), "cached")
		assertPathMissing(t, f.legacy)
	}
}

func TestAPMMigrationResumesWithMissingRoot(t *testing.T) {
	f := newAPMMigration(t)
	mustWriteFile(t, filepath.Join(f.legacy, "sample"), "cached", 0o644)
	f.run(t, nil)
	assertFileContent(t, filepath.Join(f.target, "sample"), "cached")
	assertPathMissing(t, f.legacy)
}

func TestAPMMigrationCreatesRealDirectoryWithoutLegacyData(t *testing.T) {
	for _, layout := range []string{"fresh", "empty legacy link"} {
		t.Run(layout, func(t *testing.T) {
			f := newAPMMigration(t)
			root := filepath.Dir(f.target)
			if layout == "empty legacy link" {
				if err := os.MkdirAll(filepath.Dir(f.legacy), 0o755); err != nil {
					t.Fatal(err)
				}
				mustSymlink(t, filepath.Dir(f.legacy), root)
			}
			for range 2 {
				f.run(t, nil)
				info, err := os.Lstat(root)
				if err != nil || !info.IsDir() {
					t.Fatalf("expected a real APM directory: %v, %v", info, err)
				}
			}
		})
	}
}

func TestAPMMigrationNeverMergesConflictingModuleTrees(t *testing.T) {
	for _, layout := range []string{"old and new", "two old sources"} {
		t.Run(layout, func(t *testing.T) {
			f := newAPMMigration(t)
			second := f.target
			if layout == "two old sources" {
				second = filepath.Join(f.repo, "config", "ai", "apm", "apm_modules")
				mustSymlink(t, filepath.Dir(f.legacy), filepath.Dir(f.target))
			}
			mustWriteFile(t, filepath.Join(f.legacy, "same"), "legacy", 0o644)
			mustWriteFile(t, filepath.Join(second, "same"), "other", 0o644)
			f.run(t, nil, f.legacy, second)
			assertFileContent(t, filepath.Join(f.legacy, "same"), "legacy")
			assertFileContent(t, filepath.Join(second, "same"), "other")
			if layout == "two old sources" {
				assertLink(t, filepath.Dir(f.target), filepath.Dir(f.legacy))
			}
		})
	}
}

func TestAPMMigrationRejectsLinkToFileAtLegacyRoot(t *testing.T) {
	f := newAPMMigration(t)
	oldRoot, root := filepath.Dir(f.legacy), filepath.Dir(f.target)
	mustWriteFile(t, oldRoot, "keep", 0o644)
	mustSymlink(t, oldRoot, root)
	f.run(t, nil, root, oldRoot)
	assertLink(t, root, oldRoot)
	assertFileContent(t, oldRoot, "keep")
}

func TestAPMMigrationRejectsRedirectedLegacyRoot(t *testing.T) {
	f := newAPMMigration(t)
	foreign := filepath.Join(t.TempDir(), "apm")
	mustWriteFile(t, filepath.Join(foreign, "settings"), "user-owned", 0o644)
	mustSymlink(t, filepath.Dir(foreign), filepath.Join(f.repo, "packages"))
	mustSymlink(t, foreign, filepath.Dir(f.target))

	f.run(t, nil, filepath.Dir(f.target), filepath.Dir(f.legacy))
	assertLink(t, filepath.Dir(f.target), foreign)
	assertLink(t, filepath.Join(f.repo, "packages"), filepath.Dir(foreign))
	assertFileContent(t, filepath.Join(foreign, "settings"), "user-owned")
}

func TestAPMMigrationRejectsInaccessibleRoots(t *testing.T) {
	for _, side := range []string{"source", "destination"} {
		t.Run(side, func(t *testing.T) {
			f := newAPMMigration(t)
			root := filepath.Dir(f.legacy)
			mustWriteFile(t, filepath.Join(f.legacy, "sample"), "cached", 0o644)
			if side == "source" {
				mustSymlink(t, root, filepath.Dir(f.target))
			} else {
				root = filepath.Dir(f.target)
				mustWriteFile(t, filepath.Join(root, "settings"), "keep", 0o644)
			}
			if err := os.Chmod(root, 0o600); err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() {
				if err := os.Chmod(root, 0o755); err != nil {
					t.Error(err)
				}
			})
			if _, err := os.Stat(filepath.Join(root, "unreachable")); !os.IsPermission(err) {
				t.Skip("process can traverse a non-searchable directory")
			}

			f.run(t, nil, root)

			if err := os.Chmod(root, 0o755); err != nil {
				t.Fatal(err)
			}
			assertFileContent(t, filepath.Join(f.legacy, "sample"), "cached")
			if side == "source" {
				assertLink(t, filepath.Dir(f.target), root)
			} else {
				assertFileContent(t, filepath.Join(root, "settings"), "keep")
				assertPathMissing(t, f.target)
			}
		})
	}
}

func TestAPMMigrationPreservesUnexpectedModuleObjects(t *testing.T) {
	for _, side := range []string{"source", "destination"} {
		for _, kind := range []string{"file", "dangling link", "link to user data"} {
			t.Run(side+"/"+kind, func(t *testing.T) {
				f := newAPMMigration(t)
				object := f.legacy
				if side == "destination" {
					object = f.target
					mustWriteFile(t, filepath.Join(f.legacy, "sample"), "cached", 0o644)
				}
				foreign := filepath.Join(t.TempDir(), "foreign")
				if kind == "file" {
					mustWriteFile(t, object, "keep", 0o644)
				} else {
					if kind == "link to user data" {
						mustWriteFile(t, filepath.Join(foreign, "sample"), "private", 0o644)
					}
					mustSymlink(t, foreign, object)
				}
				f.run(t, nil, object)
				if kind == "file" {
					assertFileContent(t, object, "keep")
				} else {
					assertLink(t, object, foreign)
					if kind == "link to user data" {
						assertFileContent(t, filepath.Join(foreign, "sample"), "private")
					}
				}
				if side == "destination" {
					assertFileContent(t, filepath.Join(f.legacy, "sample"), "cached")
				} else {
					assertPathMissing(t, filepath.Dir(f.target))
				}
			})
		}
	}
}

func TestAPMMigrationPreservesForeignLinkWithSimilarName(t *testing.T) {
	f := newAPMMigration(t)
	root := filepath.Dir(f.target)
	foreign := filepath.Dir(f.legacy) + "\n"
	mustWriteFile(t, filepath.Join(foreign, "settings"), "user-owned", 0o644)
	mustSymlink(t, foreign, root)

	f.run(t, nil, root)

	assertLink(t, root, foreign)
	assertFileContent(t, filepath.Join(foreign, "settings"), "user-owned")
}
