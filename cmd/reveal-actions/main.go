package main

import (
	"flag"
	"fmt"
	"os"
)

func main() {
	var tuxedo bool
	flag.BoolVar(&tuxedo, "t", false, "open in Tuxedo by default")
	flag.BoolVar(&tuxedo, "tuxedo", false, "open in Tuxedo by default")
	flag.Parse()
	editor := neovim
	if tuxedo {
		editor = tuxedoEditor
	}
	if err := run(flag.Args(), editor); err != nil {
		fmt.Fprintln(os.Stderr, "reveal-actions:", err)
		os.Exit(1)
	}
}

func run(roots []string, defaultEditor editor) error {
	files, err := findTodoFiles(roots)
	if err != nil {
		return err
	}
	if len(files) == 0 {
		return fmt.Errorf("no todo.txt found")
	}
	selected, err := pickFile(files, defaultEditor)
	if err != nil || selected == nil {
		return err
	}
	cmd, err := defaultEditor.command(selected.Key, selected.Value)
	if err != nil {
		return err
	}
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	return cmd.Run()
}
