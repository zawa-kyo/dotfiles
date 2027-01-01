// Package fzf runs a single-selection picker with a separate display label.
package fzf

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
)

type Item struct{ Label, Value string }
type Selection struct{ Key, Value string }

// Pick returns nil on cancellation or no match. The preview can use {label}
// for the displayed text and {value} for the original value. Labels must not contain tabs.
func Pick(items []Item, preview, keys string, options ...string) (*Selection, error) {
	var input strings.Builder
	for i, item := range items {
		fmt.Fprintf(&input, "%d\t%s\t%s\x00", i, item.Label, item.Value)
	}
	preview = strings.NewReplacer("{label}", "{2}", "{value}", "{3..}").Replace(preview)
	// Display the label, preview the value, and return only the stable index.
	args := []string{
		"--expect=" + keys, "--ansi", "--read0", "--print0", "--no-multi",
		"--delimiter=\t", "--with-nth=2", "--accept-nth=1",
		"--preview", preview,
	}
	cmd := exec.Command("fzf", append(args, options...)...)
	shell := os.Getenv("FZF_PREVIEW_SHELL")
	if shell == "" {
		shell = "/bin/sh"
	}
	cmd.Env = append(os.Environ(), "SHELL="+shell)
	cmd.Stdin = strings.NewReader(input.String())
	cmd.Stderr = os.Stderr
	output, err := cmd.Output()
	if err != nil {
		var exit *exec.ExitError
		if errors.As(err, &exit) && (exit.ExitCode() == 130 || exit.ExitCode() == 1) {
			return nil, nil
		}
		return nil, fmt.Errorf("fzf: %w", err)
	}
	return parseSelection(string(output), items)
}

func parseSelection(output string, items []Item) (*Selection, error) {
	key, id, ok := strings.Cut(strings.TrimSuffix(output, "\x00"), "\x00")
	i, err := strconv.Atoi(id)
	if !ok || err != nil || i < 0 || i >= len(items) {
		return nil, errors.New("invalid fzf selection")
	}
	return &Selection{Key: key, Value: items[i].Value}, nil
}
