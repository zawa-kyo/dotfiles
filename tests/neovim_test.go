package bootstrap_test

import "testing"

func TestTodoHighlightingRecoversAfterAnInstallFailure(t *testing.T) {
	runCommand(t, repositoryRoot(t), nil, "nvim", "--headless", "-u", "NONE", "-i", "NONE", "-l", "tests/testdata/nvim/todotxt.lua")
}
