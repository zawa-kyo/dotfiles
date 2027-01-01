package main

import (
	"os"
	"path/filepath"
	"strings"
	"unicode"

	"github.com/zawa-kyo/dotfiles/internal/fzf"
)

// Reuse the selected label as a sticky title without spawning a second shell.
const preview = `title={label}
title=${title%/todo.txt}
printf '%s\n' "${title##*/}"
exec bat --language=Todo.txt --style=plain --color=always --paging=never --wrap=never -- {value}`

func pickFile(files []string, preferred editor) (*fzf.Selection, error) {
	cwd, err := os.Getwd()
	if err != nil {
		return nil, err
	}
	items := make([]fzf.Item, 0, len(files))
	for _, path := range files {
		items = append(items, fzf.Item{Label: label(cwd, path), Value: path})
	}
	header := "Enter: " + string(preferred) + "   Esc: cancel\nCtrl-E: Neovim   Ctrl-T: Tuxedo"
	return fzf.Pick(items, preview, "ctrl-t,ctrl-e",
		"--height=80%", "--layout=reverse", "--prompt=actions> ",
		"--header="+header,
		"--preview-window=right,60%,wrap,~1,<54(down,55%,wrap,~1)",
	)
}

// Keep enough context to distinguish equal directory names.
func label(cwd, path string) string {
	const (
		dim   = "\033[0;90m"
		bold  = "\033[0;1m"
		reset = "\033[0m"
	)
	dir := filepath.Dir(path)
	rel, err := filepath.Rel(cwd, dir)
	if err != nil || filepath.Base(rel) == ".." {
		rel = dir
	}
	if rel == "." {
		rel = filepath.Base(dir)
	}
	prefix, name := filepath.Split(rel)
	return dim + clean(prefix) + bold + clean(name) + dim + "/todo.txt" + reset
}

// Control characters must not introduce field separators or terminal escapes.
func clean(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return '�'
		}
		return r
	}, s)
}
