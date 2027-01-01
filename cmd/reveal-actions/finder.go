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

	// Let ripgrep prune ignored directories. A positive --glob for todo.txt
	// would override .gitignore, so match the basename after enumeration.
	args := []string{
		"--files", "--null", "--hidden", "--no-config", "--glob", "!.git",
		"--no-require-git", "--no-ignore-dot", "--no-ignore-global", "--no-ignore-exclude",
		"--",
	}
	for _, root := range roots {
		abs, err := filepath.Abs(root)
		if err != nil {
			return nil, err
		}
		dir, err := filepath.EvalSymlinks(abs)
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
