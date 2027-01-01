-- Compound filetypes also source this file (e.g. markdown.mdx).
if vim.bo.filetype ~= "markdown" and vim.bo.filetype ~= "markdown.mdx" then
  return
end

local function clipboard_link()
  local target = vim.trim(vim.fn.getreg("+"))
  if target:match("^%S+$") then
    return { "[", "](" .. target .. ")" }
  end
end

require("nvim-surround").buffer_setup({ surrounds = { l = { add = clipboard_link } } })
vim.b.undo_ftplugin = (vim.b.undo_ftplugin or "") .. "\nunlet! b:nvim_surround_buffer_opts"

-- FileType can change without replacing the buffer. Undo only our mappings.
local function map(key, action, description)
  for _, mode in ipairs({ "n", "x" }) do
    vim.keymap.set(mode, key, action, { buffer = true, desc = description })
    vim.b.undo_ftplugin = vim.b.undo_ftplugin .. ("\nsilent! %sunmap <buffer> %s"):format(mode, key)
  end
end

local toggle = require("markdown-toggle")
map("tmc", toggle.checkbox, "Toggle checkbox")
map("tml", toggle.list, "Toggle list")
map("mmc", toggle.checkbox_cycle, "Toggle checkbox cycle")
