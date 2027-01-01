package main

import (
	"fmt"
	"os/exec"
)

type editor string

const (
	neovim       editor = "Neovim"
	tuxedoEditor editor = "Tuxedo"
)

// Explicit shortcuts override the launcher's default.
func (e editor) command(key, path string) (*exec.Cmd, error) {
	switch key {
	case "":
	case "ctrl-t":
		e = tuxedoEditor
	case "ctrl-e":
		e = neovim
	default:
		return nil, fmt.Errorf("unexpected fzf key %q", key)
	}
	if e == tuxedoEditor {
		return exec.Command("tuxedo", path), nil
	}
	return exec.Command("nvim", "--", path), nil
}
