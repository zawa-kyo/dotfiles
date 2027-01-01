package main

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestFindTodoFiles(t *testing.T) {
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"a b/todo.txt", "done.txt", ".git/todo.txt", "todo.txt"} {
		path := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, nil, 0600); err != nil {
			t.Fatal(err)
		}
	}
	got, err := findTodoFiles([]string{root, filepath.Join(root, "a b")})
	if err != nil {
		t.Fatal(err)
	}
	want := []string{filepath.Join(root, "a b/todo.txt"), filepath.Join(root, "todo.txt")}
	if !slices.Equal(got, want) {
		t.Fatalf("got %q, want %q", got, want)
	}
	if _, err := findTodoFiles([]string{filepath.Join(root, "missing")}); err == nil {
		t.Fatal("missing explicit root accepted")
	}
}

func TestDefaultRoots(t *testing.T) {
	notes := t.TempDir()
	t.Setenv("DIR_TODO_NOTES", notes)
	t.Setenv("GHQ_ROOT", t.TempDir())
	if got := defaultRoots(); !slices.Equal(got, []string{notes}) {
		t.Fatalf("got %q", got)
	}
}

func TestEditorCommand(t *testing.T) {
	path := "/a b/line\nbreak/todo.txt"
	for key, want := range map[string][]string{"": {"nvim", "--", path}, "ctrl-t": {"tuxedo", path}} {
		cmd, err := editorCommand([]byte(key+"\x00"+path+"\x00"), []string{path})
		if err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(cmd.Args, want) {
			t.Fatalf("got %q, want %q", cmd.Args, want)
		}
	}
	for _, output := range []string{"", "\x00unknown\x00", "other\x00" + path + "\x00"} {
		if _, err := editorCommand([]byte(output), []string{path}); err == nil {
			t.Errorf("accepted %q", output)
		}
	}
}
