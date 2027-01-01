// Package fzf provides the Go equivalent of libexec/fzf.sh.
package fzf

import (
	"os"
	"os/exec"
)

// WithPreview uses the same preview shell as run_fzf_with_preview.
func WithPreview(preview string, args ...string) *exec.Cmd {
	shell := os.Getenv("FZF_PREVIEW_SHELL")
	if shell == "" {
		shell = "/bin/sh"
	}
	cmd := exec.Command("fzf", append([]string{"--preview", preview}, args...)...)
	cmd.Env = append(os.Environ(), "SHELL="+shell)
	return cmd
}
