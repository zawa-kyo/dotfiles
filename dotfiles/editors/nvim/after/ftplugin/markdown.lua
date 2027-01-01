-- Compound and derived filetypes can source Markdown ftplugins too.
if vim.bo.filetype ~= "markdown" and vim.bo.filetype ~= "markdown.mdx" then
  return
end

local function paste_markdown_link()
  local mode = vim.fn.mode()
  if mode == "\22" then
    vim.notify("Select text or whole lines, not a block.", vim.log.levels.WARN)
    return
  end

  local url = vim.trim(vim.fn.getreg("+")):gsub("%s+", " ")
  if url == "" then
    vim.notify("Clipboard is empty.", vim.log.levels.WARN)
    return
  end
  if not url:match("^https?://") then
    vim.notify("Clipboard is not a URL. Using it as the link target.", vim.log.levels.WARN)
  end

  -- Neovim resolves selection direction, 'selection', and multibyte characters.
  local region = vim.fn.getregionpos(vim.fn.getpos("v"), vim.fn.getpos("."), { type = mode, eol = true })
  local first, last = region[1][1], region[#region][2]
  if first[4] ~= 0 or last[4] ~= 0 then
    vim.notify("Select whole characters, not virtual columns.", vim.log.levels.WARN)
    return
  end
  local start_row, end_row = first[2] - 1, last[2] - 1
  -- getregionpos uses 1-based inclusive bytes and may include the end-of-line cell.
  local start_col = first[3] - 1
  local end_col = math.min(last[3], #vim.fn.getline(last[2]))
  local lines = vim.api.nvim_buf_get_text(0, start_row, start_col, end_row, end_col, {})
  if #lines == 1 and lines[1] == "" then
    vim.notify("No text selected.", vim.log.levels.WARN)
    return
  end

  lines[1] = "[" .. lines[1]
  lines[#lines] = lines[#lines] .. "](" .. url .. ")"
  vim.cmd.normal({ vim.keycode("<Esc>"), bang = true })
  vim.api.nvim_buf_set_text(0, start_row, start_col, end_row, end_col, lines)
end

-- Remove exactly these buffer-local mappings if the filetype changes.
local function map(modes, key, action, description)
  vim.keymap.set(modes, key, action, { buffer = true, desc = description })
  for _, mode in ipairs(modes) do
    vim.b.undo_ftplugin = (vim.b.undo_ftplugin or "") .. ("\nsilent! %sunmap <buffer> %s"):format(mode, key)
  end
end

map({ "x" }, "mmp", paste_markdown_link, "Paste markdown link")

local toggle = require("markdown-toggle")
map({ "n", "x" }, "tmc", toggle.checkbox, "Toggle checkbox")
map({ "n", "x" }, "tml", toggle.list, "Toggle list")
map({ "n", "x" }, "mmc", toggle.checkbox_cycle, "Toggle checkbox cycle")
