-- Offline installer: the test decides when an install finishes and when its parser appears.
local install_attempts = 0
local installed_parsers = {}
local finish_install
package.loaded["nvim-treesitter"] = {
  setup = function() end,
  get_installed = function()
    return installed_parsers
  end,
  install = function()
    install_attempts = install_attempts + 1
    return {
      await = function(_, callback)
        finish_install = callback
      end,
    }
  end,
}

-- Install completions already run on the main thread in this headless test.
vim.schedule_wrap = function(callback)
  return callback
end
local highlighted_buffers = {}
vim.treesitter.query.get = function()
  return {}
end
vim.treesitter.start = function(buf)
  highlighted_buffers[buf] = true
end

local function open_buffer(filetype)
  local buf = vim.api.nvim_create_buf(true, false)
  vim.bo[buf].filetype = filetype
  return buf
end

local plugin = dofile("dotfiles/editors/nvim/lua/plugins/coding/nvim-treesitter.lua")
plugin.config(nil, plugin.opts)

open_buffer("text")
assert(install_attempts == 0, "unrelated buffers must not start an install")

-- A failed install can be retried by opening another todo buffer.
local first_todo = open_buffer("todotxt")
finish_install(nil, false)
local second_todo = open_buffer("todotxt")
assert(install_attempts == 2, "opening a todo buffer after failure must retry")

-- The parser appears on disk before its queries are ready.
installed_parsers = { "todotxt" }
local closing_todo = open_buffer("todotxt")
assert(install_attempts == 2, "opening another buffer must reuse the in-flight install")
assert(vim.tbl_isempty(highlighted_buffers), "highlighting must not start before the install finishes")
vim.api.nvim_buf_delete(closing_todo, { force = true })

finish_install(nil, true)
local expected = { [first_todo] = true, [second_todo] = true }
assert(vim.deep_equal(highlighted_buffers, expected), "only the still-open todo buffers should be highlighted")
