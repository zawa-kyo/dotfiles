package main

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"

	"github.com/zawa-kyo/dotfiles/internal/fzf"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "search-todo:", err)
		os.Exit(1)
	}
}

func run(roots []string) error {
	if len(roots) == 0 {
		roots = defaultRoots()
	}
	files, err := findTodoFiles(roots)
	if err != nil {
		return err
	}
	if len(files) == 0 {
		return errors.New("no todo.txt found; try search-todo DIR ...")
	}

	output, err := selectFile(files)
	if err != nil || len(output) == 0 {
		return err
	}

	editor, err := editorCommand(output, files)
	if err != nil {
		return err
	}
	editor.Stdin, editor.Stdout, editor.Stderr = os.Stdin, os.Stdout, os.Stderr
	return editor.Run()
}

// A cancelled search or an empty match leaves the editor closed.
func selectFile(files []string) ([]byte, error) {
	cmd := fzf.WithPreview("head -n 80 {}", "--read0", "--print0", "--no-multi", "--expect=ctrl-t",
		"--prompt=todo> ", "--header=Enter: Neovim   Ctrl-T: Tuxedo   Esc: cancel")
	cmd.Stdin = strings.NewReader(strings.Join(files, "\x00") + "\x00")
	cmd.Stderr = os.Stderr
	output, err := cmd.Output()
	if err != nil {
		var exit *exec.ExitError
		if errors.As(err, &exit) && (exit.ExitCode() == 130 || exit.ExitCode() == 1) {
			return nil, nil
		}
		return nil, fmt.Errorf("fzf: %w", err)
	}
	return output, nil
}

// Skip absent default locations, but report missing directories supplied by the user.
func defaultRoots() []string {
	notes := os.Getenv("DIR_TODO_NOTES")
	if notes == "" {
		notes = filepath.Join(os.Getenv("HOME"), "Documents", "todotxt")
	}
	ghq := os.Getenv("GHQ_ROOT")
	if ghq == "" {
		ghq = filepath.Join(os.Getenv("HOME"), "Git", "ghq")
	}
	tasks := filepath.Join(ghq, "github.com/zawa-kyo/lifelog/life/tasks")
	return slices.DeleteFunc([]string{notes, tasks}, func(root string) bool {
		_, err := os.Stat(root)
		return errors.Is(err, fs.ErrNotExist)
	})
}

func findTodoFiles(roots []string) ([]string, error) {
	var files []string
	for _, root := range roots {
		abs, err := filepath.Abs(root)
		if err != nil {
			return nil, err
		}
		dir, err := filepath.EvalSymlinks(abs)
		if err != nil {
			return nil, err
		}
		err = filepath.WalkDir(dir, func(path string, entry fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if entry.IsDir() && entry.Name() == ".git" {
				return filepath.SkipDir
			}
			if entry.Type().IsRegular() && entry.Name() == "todo.txt" {
				files = append(files, path)
			}
			return nil
		})
		if err != nil {
			return nil, err
		}
	}
	slices.Sort(files)
	return slices.Compact(files), nil
}

// With --expect and --print0, fzf returns the key and path as two NUL-delimited fields.
func editorCommand(output []byte, files []string) (*exec.Cmd, error) {
	key, path, ok := strings.Cut(strings.TrimSuffix(string(output), "\x00"), "\x00")
	if !ok || !slices.Contains(files, path) {
		return nil, errors.New("invalid fzf selection")
	}
	switch key {
	case "":
		return exec.Command("nvim", "--", path), nil
	case "ctrl-t":
		return exec.Command("tuxedo", path), nil
	default:
		return nil, fmt.Errorf("unexpected fzf key %q", key)
	}
}
