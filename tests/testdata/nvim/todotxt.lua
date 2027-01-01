-- Exercise FileType events offline; the installer double lets us finish each attempt explicitly.
local attempts = 0
local artifacts = {}
local finish
package.loaded["nvim-treesitter"] = {
  setup = function() end,
  get_installed = function()
    return artifacts
  end,
  install = function()
    attempts = attempts + 1
    return {
      await = function(_, callback)
        finish = callback
      end,
    }
  end,
}

local highlighted = {}
vim.treesitter.query.get = function()
  return {}
end
vim.treesitter.start = function(buf)
  highlighted[buf] = true
end
local spec = dofile("dotfiles/editors/nvim/lua/plugins/coding/nvim-treesitter.lua")
spec.config(nil, spec.opts)

local function open(filetype)
  local buf = vim.api.nvim_create_buf(true, false)
  vim.bo[buf].filetype = filetype
  return buf
end

local unrelated = open("text")
assert(attempts == 0, "other filetypes must not trigger an install")

local first = open("todotxt")
finish(nil, false)
local second
vim.schedule(function()
  second = open("todotxt")
end)
assert(vim.wait(1000, function()
  return second ~= nil
end) and attempts == 2, "opening a todo buffer after a failed install must retry")
artifacts = { "todotxt" } -- The parser appears on disk before the installer finishes.
local closed = open("todotxt")
assert(attempts == 2 and not next(highlighted), "wait for the in-flight install, even when the parser is on disk")
vim.api.nvim_buf_delete(closed, { force = true })

finish(nil, true)
assert(
  vim.wait(1000, function()
    return highlighted[first] and highlighted[second]
  end),
  "all remaining todo buffers should be highlighted"
)
assert(not highlighted[closed] and not highlighted[unrelated], "closed and unrelated buffers must not be touched")
