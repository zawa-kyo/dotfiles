-- The todotxt filetype also covers done.txt, which is an archive.
if vim.g.vscode or vim.fn.expand("%:t") ~= "todo.txt" then
  return
end

local function open_tuxedo()
  local file = vim.api.nvim_buf_get_name(0)
  if vim.bo.modified or vim.fn.filereadable(file) == 0 then
    vim.notify("Save todo.txt before opening Tuxedo", vim.log.levels.WARN)
    return
  end

  if vim.fn.executable("tuxedo") == 0 then
    vim.notify("tuxedo not found in PATH", vim.log.levels.ERROR)
    return
  end

  require("snacks").terminal({ "tuxedo", file }, {
    cwd = vim.fs.dirname(file),
    win = { position = "float", border = "rounded", title = " Tuxedo " },
  })
end

vim.api.nvim_buf_create_user_command(0, "Tuxedo", open_tuxedo, { desc = "Reveal in Tuxedo" })
vim.keymap.set("n", "rT", open_tuxedo, { buffer = true, desc = "Reveal in Tuxedo" })

local undo = "delcommand -buffer Tuxedo | nunmap <buffer> rT"
vim.b.undo_ftplugin = vim.b.undo_ftplugin and (vim.b.undo_ftplugin .. " | " .. undo) or undo
