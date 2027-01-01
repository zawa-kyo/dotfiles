-- Install the parser on first use without delaying unrelated buffers.
local function setup_todotxt_highlighting(treesitter)
  local installation
  local function start(buf)
    if vim.api.nvim_buf_is_loaded(buf) and vim.bo[buf].filetype == "todotxt" then
      vim.treesitter.start(buf, "todotxt")
    end
  end

  vim.api.nvim_create_autocmd("FileType", {
    group = vim.api.nvim_create_augroup("TodoTxtHighlighting", { clear = true }),
    pattern = "todotxt",
    callback = function(event)
      if vim.tbl_contains(treesitter.get_installed("parsers"), "todotxt") then
        start(event.buf)
        return
      end

      -- Multiple todo buffers share the same asynchronous installation.
      installation = installation or treesitter.install({ "todotxt" })
      installation:await(vim.schedule_wrap(function(err, installed)
        if not err and installed then
          start(event.buf)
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
    treesitter.setup(opts)
    if not vim.g.vscode then
      setup_todotxt_highlighting(treesitter)
    end
  end,
}
