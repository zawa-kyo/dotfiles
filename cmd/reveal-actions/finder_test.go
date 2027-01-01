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

func TestDefaultSearchOnlyWalksCurrentDirectory(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "child")
	if err := os.Mkdir(dir, 0755); err != nil {
		t.Fatal(err)
	}
	for _, base := range []string{root, dir} {
		if err := os.WriteFile(filepath.Join(base, "todo.txt"), nil, 0600); err != nil {
			t.Fatal(err)
		}
	}
	t.Chdir(dir)
	got, err := findTodoFiles(nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || filepath.Base(filepath.Dir(got[0])) != "child" {
		t.Fatalf("got %q", got)
	}
}

func TestGitignoreRules(t *testing.T) {
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	for name, content := range map[string]string{
		".gitignore":                "node_modules/\n*.txt\n!todo.txt\n",
		"nested/.gitignore":         "/todo.txt\n",
		"node_modules/pkg/todo.txt": "",
		"nested/todo.txt":           "",
		"nested/keep/todo.txt":      "",
		".hidden/todo.txt":          "",
	} {
		path := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0600); err != nil {
			t.Fatal(err)
		}
	}
	got, err := findTodoFiles([]string{root})
	if err != nil {
		t.Fatal(err)
	}
	want := []string{filepath.Join(root, ".hidden/todo.txt"), filepath.Join(root, "nested/keep/todo.txt")}
	if !slices.Equal(got, want) {
		t.Fatalf("got %q, want %q", got, want)
	}
}
