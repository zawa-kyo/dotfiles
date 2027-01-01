-- Report todotxt.nvim setup failures through the configured notification history.
local function notify_setup_error(message)
  vim.notify(message, vim.log.levels.ERROR, { title = "todotxt.nvim" })
end

-- Create an empty todo.txt data file when it does not exist.
local function ensure_file(path)
  local stat = vim.uv.fs_stat(path)
  if stat then
    if stat.type == "file" then
      return true
    end
    return false, path .. " exists and is not a file"
  end

  local ok, result = pcall(vim.fn.writefile, {}, path)
  if not ok then
    return false, result
  end
  if result ~= 0 then
    return false, "writefile returned " .. result .. " for " .. path
  end
  return true
end

-- The LSP runs commands in the requesting buffer, but archiving always writes the configured pair.
local function guard_shared_archive(plugin)
  local archive = plugin.move_done_tasks
  plugin.move_done_tasks = function()
    local path = vim.api.nvim_buf_get_name(0)
    if path ~= plugin.config.todotxt and path ~= plugin.config.donetxt then
      return "Move done tasks is only available in DIR_TODO_NOTES. Use :Tuxedo for this project."
    end
    return archive()
  end
end

-- Prepare todo.txt storage and configure the plugin.
local function setup_todotxt()
  local todo_notes_dir = vim.env.DIR_TODO_NOTES
  if not todo_notes_dir or todo_notes_dir == "" then
    notify_setup_error("DIR_TODO_NOTES is not set")
    return
  end

  todo_notes_dir = vim.fs.normalize(todo_notes_dir)
  local ok, result = pcall(vim.fn.mkdir, todo_notes_dir, "p")
  if not ok or result == -1 or vim.fn.isdirectory(todo_notes_dir) ~= 1 then
    notify_setup_error("Failed to create todo notes directory: " .. todo_notes_dir .. ": " .. tostring(result))
    return
  end

  local todotxt = vim.fs.joinpath(todo_notes_dir, "todo.txt")
  local donetxt = vim.fs.joinpath(todo_notes_dir, "done.txt")
  for _, path in ipairs({ todotxt, donetxt }) do
    local created, err = ensure_file(path)
    if not created then
      notify_setup_error("Failed to create todo.txt data file: " .. tostring(err))
      return
    end
  end

  local configured, err = pcall(function()
    local plugin = require("todotxt")
    plugin.setup({
      todotxt = todotxt,
      donetxt = donetxt,
      ghost_text = { enable = false },
    })
    guard_shared_archive(plugin)
  end)
  if not configured then
    notify_setup_error("Failed to configure todotxt.nvim: " .. tostring(err))
  end
end

-- Run a todotxt command only after plugin setup has registered it.
local function run_todotxt_command(command)
  return function()
    local name = command:match("^%S+")
    if not name or vim.fn.exists(":" .. name) ~= 2 then
      notify_setup_error(command .. " is unavailable; check DIR_TODO_NOTES and restart Neovim")
      return
    end

    local ok, err = pcall(vim.cmd, command)
    if not ok then
      notify_setup_error("Failed to run " .. command .. ": " .. tostring(err))
    end
  end
end

return {
  "phrmendes/todotxt.nvim",

  ft = "todotxt",
  cmd = { "TodoTxt", "DoneTxt" },
  cond = not vim.g.vscode,

  init = function()
    vim.filetype.add({
      filename = {
        ["todo.txt"] = "todotxt",
        ["done.txt"] = "todotxt",
      },
    })
  end,

  keys = {
    {
      "<leader>nT",
      run_todotxt_command("TodoTxt new"),
      desc = "New todo entry",
    },
    {
      "<leader>tTm",
      run_todotxt_command("TodoTxt"),
      desc = "Toggle todo.txt",
    },
    {
      "<leader>tTd",
      run_todotxt_command("DoneTxt"),
      desc = "Toggle done.txt",
    },
    {
      "<leader>tTg",
      run_todotxt_command("TodoTxt ghost"),
      desc = "Toggle todo ghost text",
    },
  },

  config = setup_todotxt,
}
