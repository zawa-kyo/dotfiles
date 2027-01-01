package main

import (
	"regexp"
	"slices"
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

func TestLabelsDistinguishRootFromSameNamedChild(t *testing.T) {
	const cwd = "/repo/work"
	colors := regexp.MustCompile(`\x1b\[[0-9;]*m`)
	for _, want := range []string{"./todo.txt", "work/todo.txt", "life/active/todo.txt", "shop/active/todo.txt"} {
		got := colors.ReplaceAllString(label(cwd, cwd+"/"+want), "")
		if got != want {
			t.Errorf("label: got %q, want %q", got, want)
		}
	}
}
