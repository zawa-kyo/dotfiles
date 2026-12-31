package bootstrap_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

type bunBins struct {
	home, repo, managed, public string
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
	return bunBins{home, repo, filepath.Join(home, "global", "node_modules", ".bin"), filepath.Join(home, "bin")}
}

// Run the real installer; only Bun's dependency installation is stubbed.
func (b bunBins) install(t *testing.T, wantCollision string) {
	t.Helper()
	cmd := exec.Command("bash", filepath.Join(b.repo, "setup", "install-bun.sh"))
	cmd.Env = testEnvironment(b.home, map[string]string{
		"PATH":                    pathWithPrefix(filepath.Join(b.home, "stub")),
		"DIR_BUN_SOURCE":          filepath.Join(b.home, "declarations"),
		"DIR_BUN_PREVIOUS_SOURCE": filepath.Join(b.home, "previous"),
		"DIR_BUN_LEGACY_SOURCE":   filepath.Join(b.home, "legacy"),
		"DIR_BUN_GLOBAL":          filepath.Join(b.home, "global"),
		"DIR_BUN_BIN":             b.public,
	})
	out, err := cmd.CombinedOutput()
	if wantCollision == "" {
		if err != nil {
			t.Fatalf("install: %v\n%s", err, out)
		}
	} else if err == nil || !strings.Contains(string(out), "Unmanaged Bun bin collision: "+wantCollision) {
		t.Fatalf("want a nonzero exit naming collision %s, got %v\n%s", wantCollision, err, out)
	}
}

func TestBunBinCollisionAbortsBeforePruningOrPublishing(t *testing.T) {
	for _, kind := range []string{"live link", "dangling link", "relative link", "directory alias", "different command", "unproven layout", "trailing newline", "file", "directory"} {
		t.Run(kind, func(t *testing.T) {
			b := newBunBins(t)
			// A would be pruned and B published if we modified the bin directory before reaching Z.
			a, z := filepath.Join(b.public, "A"), filepath.Join(b.public, "Z")
			mustSymlink(t, filepath.Join(b.managed, "A"), a)
			mustWriteFile(t, filepath.Join(b.managed, "B"), "b", 0o755)
			mustWriteFile(t, filepath.Join(b.managed, "Z"), "z", 0o755)
			foreign := filepath.Join(b.home, "foreign")
			var target string
			switch kind {
			case "live link":
				mustWriteFile(t, foreign, "mine", 0o755)
				target = foreign
			case "dangling link":
				target = foreign
			case "relative link":
				target = "../global/node_modules/.bin/Z"
			case "directory alias":
				alias := filepath.Join(b.home, "alias")
				mustSymlink(t, b.managed, alias)
				target = filepath.Join(alias, "Z")
			case "different command":
				target = filepath.Join(b.managed, "B")
			case "unproven layout":
				target = filepath.Join(b.repo, "packages", "bun", "node_modules", ".bin", "Z")
			case "trailing newline":
				target = filepath.Join(b.managed, "Z") + "\n"
			case "file":
				mustWriteFile(t, z, "mine", 0o644)
			case "directory":
				mustWriteFile(t, filepath.Join(z, "mine"), "mine", 0o644)
			}
			if target != "" {
				mustSymlink(t, target, z)
			}
			b.install(t, z)
			assertLink(t, a, filepath.Join(b.managed, "A"))
			assertPathMissing(t, filepath.Join(b.public, "B"))
			if target != "" {
				assertLink(t, z, target)
			}
			switch kind {
			case "file":
				assertFileContent(t, z, "mine")
			case "directory":
				assertFileContent(t, filepath.Join(z, "mine"), "mine")
			case "live link":
				assertFileContent(t, foreign, "mine")
			}
		})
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
		assertLink(t, filepath.Join(b.public, name), filepath.Join(b.managed, name))
	}
	assertPathMissing(t, stale)
	assertLink(t, foreign, "../missing")
	assertLink(t, alias, executable)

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
