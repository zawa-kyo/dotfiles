package main

import (
	"slices"
	"strings"
	"testing"
)

func TestEditorShortcuts(t *testing.T) {
	path := "/a b/line\nbreak/todo.txt"
	for _, preferred := range []editor{neovim, tuxedoEditor} {
		for key, target := range map[string]editor{"": preferred, "ctrl-e": neovim, "ctrl-t": tuxedoEditor} {
			cmd, err := preferred.command(key, path)
			if err != nil {
				t.Fatal(err)
			}
			want := []string{"nvim", "--", path}
			if target == tuxedoEditor {
				want = []string{"tuxedo", path}
			}
			if !slices.Equal(cmd.Args, want) {
				t.Fatalf("%s %q: got %q, want %q", preferred, key, cmd.Args, want)
			}
		}
	}
}

func TestLabel(t *testing.T) {
	for _, dir := range []string{"work", "life"} {
		got := label("/repo", "/repo/"+dir+"/active/todo.txt")
		if !strings.Contains(got, dir+"/\033[0;1mactive\033[0;90m/todo.txt") {
			t.Errorf("missing context or emphasis: %q", got)
		}
	}
	if got := label("/repo", "/repo/todo.txt"); !strings.Contains(got, "repo") {
		t.Errorf("missing current directory: %q", got)
	}
}
