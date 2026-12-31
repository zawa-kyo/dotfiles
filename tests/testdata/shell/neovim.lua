-- Exercise the commands as users invoke them, without bootstrapping plugins.
local default_shell = vim.o.shell
dofile("dotfiles/editors/nvim/lua/config/options.lua")
assert(vim.o.shell == default_shell, "unexpected shell: " .. vim.o.shell)

vim.cmd([[silent !printf command-ok > "$HOME/command.out"]])
assert(vim.v.shell_error == 0, ":! failed")

vim.cmd.terminal()
local job = vim.b.terminal_job_id
vim.fn.chansend(job, [[printf terminal-ok > "$HOME/terminal.out"; exit]] .. "\n")
assert(vim.fn.jobwait({ job }, 5000)[1] == 0, ":terminal failed or timed out")
