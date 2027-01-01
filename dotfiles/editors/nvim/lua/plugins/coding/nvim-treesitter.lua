-- Check the query as well: a partial install can start a highlighter with no colors.
local function start_todotxt(buf)
  local ok, query = pcall(vim.treesitter.query.get, "todotxt", "highlights")
  if ok and query and pcall(vim.treesitter.start, buf, "todotxt") then
    return
  end
  vim.notify_once("Todo.txt highlighting unavailable. Run :TSInstall! todotxt and restart Neovim.", vim.log.levels.WARN)
end

local function setup_todotxt_highlighting(treesitter)
  local installing = false
  vim.api.nvim_create_autocmd("FileType", {
    group = vim.api.nvim_create_augroup("TodoTxtHighlighting", { clear = true }),
    pattern = "todotxt",
    callback = function(event)
      -- The installer writes the parser before its queries. Wait for both.
      if installing then
        return
      end
      if vim.list_contains(treesitter.get_installed(), "todotxt") then
        start_todotxt(event.buf)
        return
      end

      installing = true
      treesitter.install("todotxt"):await(vim.schedule_wrap(function(err, installed)
        installing = false
        if err or not installed then
          return
        end

        for _, buf in ipairs(vim.api.nvim_list_bufs()) do
          if vim.api.nvim_buf_is_loaded(buf) and vim.bo[buf].filetype == "todotxt" then
            start_todotxt(buf)
          end
        end
      end))
    end,
  })
end

return {
  "nvim-treesitter/nvim-treesitter",
  branch = "main",
  -- nvim-treesitter main does not support lazy-loading.
  lazy = false,

  dependencies = {
    {
      "nvim-treesitter/nvim-treesitter-textobjects",
      branch = "main",
    },
    "nvim-treesitter/nvim-treesitter-context",
  },
  build = ":TSUpdate",
  opts = {
    install_dir = vim.fn.stdpath("data") .. "/site",
  },
  config = function(_, opts)
    local treesitter = require("nvim-treesitter")
    if not vim.g.vscode then
      -- Neovim skips missing runtime directories when it builds its search path.
      vim.fn.mkdir(opts.install_dir, "p")
      setup_todotxt_highlighting(treesitter)
    end
    treesitter.setup(opts)
  end,
}
