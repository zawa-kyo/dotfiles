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
  build = function()
    local treesitter = require("nvim-treesitter")
    if not vim.g.vscode then
      assert(treesitter.install({ "todotxt" }):wait(), "Failed to install the todotxt parser; see :TSLog")
    end
    -- Like :TSUpdate, but finish before a headless plugin update exits.
    assert(treesitter.update():wait(), "Failed to update Tree-sitter parsers; see :TSLog")
  end,
  opts = {
    install_dir = vim.fn.stdpath("data") .. "/site",
  },
  config = function(_, opts)
    vim.fn.mkdir(opts.install_dir, "p")
    require("nvim-treesitter").setup(opts)
  end,
}
