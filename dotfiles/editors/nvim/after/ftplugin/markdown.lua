-- Compound filetypes also source this file (e.g. markdown.mdx).
if vim.bo.filetype ~= "markdown" and vim.bo.filetype ~= "markdown.mdx" then
  return
end

-- FileType can change without replacing the buffer. Undo only our mappings.
local function map(key, action, description)
  for _, mode in ipairs({ "n", "x" }) do
    vim.keymap.set(mode, key, action, { buffer = true, desc = description })
    vim.b.undo_ftplugin = (vim.b.undo_ftplugin or "") .. ("\nsilent! %sunmap <buffer> %s"):format(mode, key)
  end
end

local toggle = require("markdown-toggle")
map("tmc", toggle.checkbox, "Toggle checkbox")
map("tml", toggle.list, "Toggle list")
map("mmc", toggle.checkbox_cycle, "Toggle checkbox cycle")
