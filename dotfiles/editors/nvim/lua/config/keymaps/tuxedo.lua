if vim.g.vscode then
  return
end

local function open_tuxedo()
  local file = vim.api.nvim_buf_get_name(0)
  local name = vim.fs.basename(file)
  if name ~= "todo.txt" and name ~= "done.txt" then
    vim.notify("Expected todo.txt or done.txt", vim.log.levels.WARN)
    return
  end

  if vim.bo.modified or vim.fn.filereadable(file) == 0 then
    vim.notify("Save the file before opening Tuxedo", vim.log.levels.WARN)
    return
  end

  if vim.fn.executable("tuxedo") == 0 then
    vim.notify("tuxedo not found in PATH", vim.log.levels.ERROR)
    return
  end

  local cwd = vim.fs.dirname(file)
  local archive = name == "done.txt"
  local target = archive and vim.fs.joinpath(cwd, "todo.txt") or file

  if archive and vim.fn.filereadable(target) == 0 then
    vim.notify("Missing sibling todo.txt", vim.log.levels.WARN)
    return
  end

  -- Opening done.txt as the active file can erase the archive.
  require("snacks").terminal({ "tuxedo", target }, {
    cwd = cwd,
    env = archive and { DONE_FILE = file } or nil,
    win = { position = "float", border = "rounded", title = " Tuxedo " },
  })

  if archive then
    vim.notify("Press a to view the archive")
  end
end

local opts = { desc = "Reveal in Tuxedo" }
vim.api.nvim_create_user_command("Tuxedo", open_tuxedo, opts)
vim.keymap.set("n", "rT", open_tuxedo, opts)
