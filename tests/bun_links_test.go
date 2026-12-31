package bootstrap_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

type bunBins struct {
	home, repo, runtime, managed, public string
}

func newBunBins(t *testing.T) bunBins {
	t.Helper()
	// Match the absolute spellings emitted by the installer, including on macOS.
	home, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	repo, err := filepath.EvalSymlinks(repositoryRoot(t))
	if err != nil {
		t.Fatal(err)
	}
	for _, file := range []string{"package.json", "bun.lock", "bunfig.toml"} {
		mustWriteFile(t, filepath.Join(home, "declarations", file), "", 0o644)
	}
	mustWriteFile(t, filepath.Join(home, "stub", "bun"), "#!/bin/sh\nexit 0\n", 0o755)
	runtime := filepath.Join(home, "global")
	return bunBins{home, repo, runtime, filepath.Join(runtime, "node_modules", ".bin"), filepath.Join(home, "bin")}
}

// Run the real installer; only Bun's dependency installation is stubbed.
func (b bunBins) install(t *testing.T, wantError string) {
	t.Helper()
	cmd := exec.Command("bash", filepath.Join(b.repo, "setup", "install-bun.sh"))
	cmd.Env = testEnvironment(b.home, map[string]string{
		"PATH":                    pathWithPrefix(filepath.Join(b.home, "stub")),
		"DIR_BUN_SOURCE":          filepath.Join(b.home, "declarations"),
		"DIR_BUN_PREVIOUS_SOURCE": filepath.Join(b.home, "previous"),
		"DIR_BUN_LEGACY_SOURCE":   filepath.Join(b.home, "legacy"),
		"DIR_BUN_GLOBAL":          b.runtime,
		"DIR_BUN_BIN":             b.public,
	})
	out, err := cmd.CombinedOutput()
	if wantError == "" {
		if err != nil {
			t.Fatalf("install: %v\n%s", err, out)
		}
	} else if err == nil || !strings.Contains(string(out), wantError) {
		t.Fatalf("want a nonzero exit reporting %q, got %v\n%s", wantError, err, out)
	}
}

func TestBunRejectsForeignRuntimeDirectory(t *testing.T) {
	for _, name := range []string{"declarations", "previous", "legacy"} {
		t.Run(name, func(t *testing.T) {
			b := newBunBins(t)
			foreign := filepath.Join(b.home, name) + "\n"
			marker := filepath.Join(foreign, "user-data")
			mustWriteFile(t, marker, "mine", 0o644)
			mustSymlink(t, foreign, b.runtime)

			b.install(t, "Refusing to replace an unmanaged Bun symlink: "+b.runtime)

			assertExactLinkTarget(t, b.runtime, foreign)
			assertFileContent(t, marker, "mine")
		})
	}
}

func TestBunMigratesDataFromLegacyLayouts(t *testing.T) {
	for _, layout := range []string{"previous", "legacy"} {
		t.Run(layout, func(t *testing.T) {
			b := newBunBins(t)
			source := filepath.Join(b.home, layout)
			modules := filepath.Join(source, "node_modules")
			mustWriteFile(t, filepath.Join(modules, ".bin", "cli"), "cached", 0o755)
			mustSymlink(t, source, b.runtime)

			b.install(t, "")

			assertFileContent(t, filepath.Join(b.managed, "cli"), "cached")
			assertExactLinkTarget(t, filepath.Join(b.public, "cli"), filepath.Join(b.managed, "cli"))
			assertPathMissing(t, modules)
		})
	}
}

func TestBunMigratesKnownRelativeRuntimeLinks(t *testing.T) {
	for _, target := range []string{"declarations", "previous", "legacy"} {
		t.Run(target, func(t *testing.T) {
			b := newBunBins(t)
			// The previous and legacy links can be dangling after a checkout changes.
			mustSymlink(t, target, b.runtime)
			oldCLI := filepath.Join(b.home, "declarations", "node_modules", ".bin", "cli")
			mustWriteFile(t, oldCLI, "cached", 0o755)

			b.install(t, "")

			assertPathMissing(t, oldCLI)
			assertFileContent(t, filepath.Join(b.managed, "cli"), "cached")
			assertExactLinkTarget(t, filepath.Join(b.public, "cli"), filepath.Join(b.managed, "cli"))
		})
	}
}

func TestBunRejectsDistinctModuleTrees(t *testing.T) {
	b := newBunBins(t)
	runtimeModules := filepath.Join(b.runtime, "node_modules")
	foreignModules := runtimeModules + "\n"
	sourceModules := filepath.Join(b.home, "declarations", "node_modules")
	runtimeCLI := filepath.Join(b.managed, "cli")
	foreignMarker := filepath.Join(foreignModules, "user-data")
	mustWriteFile(t, runtimeCLI, "installed", 0o755)
	mustWriteFile(t, foreignMarker, "mine", 0o644)
	mustSymlink(t, foreignModules, sourceModules)

	b.install(t, "Refusing to replace existing Bun modules: "+runtimeModules)

	assertExactLinkTarget(t, sourceModules, foreignModules)
	assertFileContent(t, runtimeCLI, "installed")
	assertFileContent(t, foreignMarker, "mine")
}

func TestBunPublishesBinsFromExactRuntimePath(t *testing.T) {
	b := newBunBins(t)
	foreignCLI := filepath.Join(b.managed, "foreign")
	mustWriteFile(t, foreignCLI, "mine", 0o755)
	b.runtime += "\n"
	b.managed = filepath.Join(b.runtime, "node_modules", ".bin")
	managedCLI := filepath.Join(b.managed, "cli")
	mustWriteFile(t, managedCLI, "installed", 0o755)

	b.install(t, "")

	assertExactLinkTarget(t, filepath.Join(b.public, "cli"), managedCLI)
	assertPathMissing(t, filepath.Join(b.public, "foreign"))
	assertFileContent(t, foreignCLI, "mine")
}

func TestBunBinCollisionAbortsBeforePruningOrPublishing(t *testing.T) {
	b := newBunBins(t)
	// A would be pruned and B published if the installer modified links before checking Z.
	stale := filepath.Join(b.public, "A")
	fresh := filepath.Join(b.public, "B")
	collision := filepath.Join(b.public, "Z")
	foreign := filepath.Join(b.home, "foreign")
	mustSymlink(t, filepath.Join(b.managed, "A"), stale)
	mustWriteFile(t, filepath.Join(b.managed, "B"), "new", 0o755)
	mustWriteFile(t, filepath.Join(b.managed, "Z"), "new", 0o755)
	mustWriteFile(t, foreign, "mine", 0o755)
	mustSymlink(t, foreign, collision)

	b.install(t, "Unmanaged Bun bin collision: "+collision)

	assertExactLinkTarget(t, stale, filepath.Join(b.managed, "A"))
	assertPathMissing(t, fresh)
	assertExactLinkTarget(t, collision, foreign)
	assertFileContent(t, foreign, "mine")
}

func TestBunBinRejectsUnmanagedLinkTargets(t *testing.T) {
	for _, kind := range []string{"dangling link", "relative link", "directory alias", "different command", "unproven layout", "trailing newline"} {
		t.Run(kind, func(t *testing.T) {
			b := newBunBins(t)
			cli := filepath.Join(b.public, "cli")
			managed := filepath.Join(b.managed, "cli")
			mustWriteFile(t, managed, "new", 0o755)

			var target string
			switch kind {
			case "dangling link":
				target = filepath.Join(b.home, "missing")
			case "relative link":
				target = "../global/node_modules/.bin/cli"
			case "directory alias":
				alias := filepath.Join(b.home, "alias")
				mustSymlink(t, b.managed, alias)
				target = filepath.Join(alias, "cli")
			case "different command":
				target = filepath.Join(b.managed, "other")
				mustWriteFile(t, target, "other", 0o755)
			case "unproven layout":
				target = filepath.Join(b.repo, "packages", "bun", "node_modules", ".bin", "cli")
			case "trailing newline":
				target = managed + "\n"
			}
			mustSymlink(t, target, cli)

			b.install(t, "Unmanaged Bun bin collision: "+cli)

			assertExactLinkTarget(t, cli, target)
		})
	}
}

func TestBunBinPreservesUserFilesAndDirectories(t *testing.T) {
	for _, test := range []struct{ name, child string }{
		{"file", ""},
		{"directory", "mine"},
	} {
		t.Run(test.name, func(t *testing.T) {
			b := newBunBins(t)
			cli := filepath.Join(b.public, "cli")
			data := filepath.Join(cli, test.child)
			mustWriteFile(t, filepath.Join(b.managed, "cli"), "new", 0o755)
			mustWriteFile(t, data, "mine", 0o644)

			b.install(t, "Unmanaged Bun bin collision: "+cli)

			assertFileContent(t, data, "mine")
		})
	}
}

// Ownership depends on exact link text, not the resolved or cleaned path.
func assertExactLinkTarget(t *testing.T, path, expected string) {
	t.Helper()
	actual, err := os.Readlink(path)
	if err != nil {
		t.Fatalf("read symlink %s: %v", path, err)
	}
	if actual != expected {
		t.Fatalf("%s points to %q, want %q", path, actual, expected)
	}
}

func TestBunBinsUpgradeKnownLinksAndLeaveUnrelatedLinksAlone(t *testing.T) {
	b := newBunBins(t)
	for name, oldDir := range map[string]string{"previous-cli": "config/tools/bun", "original-cli": "bun"} {
		mustWriteFile(t, filepath.Join(b.managed, name), "new", 0o755)
		mustSymlink(t, filepath.Join(b.repo, oldDir, "node_modules", ".bin", name), filepath.Join(b.public, name))
	}
	stale := filepath.Join(b.public, "stale")
	mustSymlink(t, filepath.Join(b.managed, "stale"), stale)
	foreign := filepath.Join(b.public, "foreign")
	mustSymlink(t, "../missing", foreign)
	fresh := filepath.Join(b.managed, "fresh")
	executable := filepath.Join(b.home, "global", "node_modules", "pkg", "cli.js")
	mustWriteFile(t, executable, "fresh", 0o755)
	mustSymlink(t, "../pkg/cli.js", fresh)
	alias := filepath.Join(b.public, "personal-alias")
	mustSymlink(t, executable, alias)

	b.install(t, "")
	for _, name := range []string{"previous-cli", "original-cli", "fresh"} {
		assertExactLinkTarget(t, filepath.Join(b.public, name), filepath.Join(b.managed, name))
	}
	assertPathMissing(t, stale)
	assertExactLinkTarget(t, foreign, "../missing")
	assertExactLinkTarget(t, alias, executable)

	publicFresh := filepath.Join(b.public, "fresh")
	// Keep the old inode allocated so unlink/recreate cannot recycle it.
	if err := os.Link(publicFresh, filepath.Join(b.home, "inode-guard")); err != nil {
		t.Fatal(err)
	}
	before, err := os.Lstat(publicFresh)
	if err != nil {
		t.Fatal(err)
	}
	b.install(t, "")
	after, err := os.Lstat(publicFresh)
	if err != nil || !os.SameFile(before, after) {
		t.Fatalf("unchanged public link was recreated: %v", err)
	}
}
