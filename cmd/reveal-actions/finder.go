package main

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
)

func findTodoFiles(roots []string) ([]string, error) {
	if len(roots) == 0 {
		roots = []string{"."}
	}

	// A file type filters rg's output without overriding .gitignore like a positive glob.
	args := []string{
		"--files", "--null", "--hidden", "--no-config", "--glob", "!.git",
		"--type-add", "todos:todo.txt", "--type", "todos",
		"--no-require-git", "--no-ignore-dot", "--no-ignore-global", "--no-ignore-exclude",
		"--",
	}
	for _, root := range roots {
		dir, err := physicalPath(root)
		if err != nil {
			return nil, err
		}
		args = append(args, dir)
	}
	cmd := exec.Command("rg", args...)
	cmd.Stderr = os.Stderr
	output, err := cmd.Output()
	if err != nil {
		var exit *exec.ExitError
		if errors.As(err, &exit) && exit.ExitCode() == 1 {
			return nil, nil
		}
		return nil, err
	}

	var files []string
	for path := range strings.SplitSeq(string(output), "\x00") {
		if filepath.Base(path) == "todo.txt" {
			files = append(files, path)
		}
	}
	slices.Sort(files)
	return slices.Compact(files), nil
}

func physicalPath(path string) (string, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	return filepath.EvalSymlinks(abs)
}
