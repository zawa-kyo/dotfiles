local utils = require("config.utils")
local opts = utils.getOpts
local keymap = utils.getKeymap

--------------------
-- Escape: Close helpers
--------------------

-- Close only matching windows in the current tab. Keep Neovim's normal close protections.
local function close_windows(predicate)
  local closed = false
  for _, win in ipairs(vim.api.nvim_tabpage_list_wins(0)) do
    if vim.api.nvim_win_is_valid(win) and predicate(win) then
      local ok = pcall(vim.api.nvim_win_close, win, false)
      closed = closed or ok
    end
  end
  return closed
end

-- Check if a window is a floating window
-- @param win integer
-- @return boolean
local function is_floating_window(win)
  return vim.api.nvim_win_get_config(win).relative ~= ""
end

-- Check if a window belongs to the persistent Snacks explorer.
-- @param win integer
-- @return boolean
local function is_explorer_window(win)
  local snacks = package.loaded["snacks"]
  if not snacks or not snacks.picker then
    return false
  end

  for _, picker in ipairs(snacks.picker.get({ source = "explorer" })) do
    local layout = picker.layout
    if layout then
      local windows = { layout.root }
      vim.list_extend(windows, vim.tbl_values(layout.wins or {}))
      vim.list_extend(windows, vim.tbl_values(layout.box_wins or {}))

      for _, picker_win in ipairs(windows) do
        if picker_win and picker_win.win == win then
          return true
        end
      end
    end
  end

  return false
end

-- Check if Escape may close a floating window.
-- @param win integer
-- @return boolean
local function is_closable_floating_window(win)
  return is_floating_window(win) and not is_explorer_window(win)
end

-- Check if a window is a Noice window
-- @param win integer
-- @return boolean
local function is_noice_window(win)
  local buf = vim.api.nvim_win_get_buf(win)
  return vim.bo[buf].filetype == "noice"
end

-- Close local transient windows first; otherwise clear the search highlight.
local function close_window()
  local origin = vim.api.nvim_get_current_win()
  if close_windows(is_closable_floating_window) or close_windows(is_noice_window) then
    -- WinClosed handlers can focus a popup's owner instead of the split where Esc was pressed.
    if vim.api.nvim_win_is_valid(origin) then
      vim.api.nvim_set_current_win(origin)
    end
    return
  end
  vim.cmd("nohlsearch")
end

keymap("n", "<Esc>", close_window, opts("Close hover or clear search highlight"))
