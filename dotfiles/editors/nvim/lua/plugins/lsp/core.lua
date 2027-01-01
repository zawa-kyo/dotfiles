-- Core LSP tooling: Neoconf, Mason, and mason-lspconfig wiring
local servers = {
  "gopls", -- Go
  "jdtls", -- Java
  "lua_ls", -- Lua
  "marksman", -- Markdown
  "pyright", -- Python
  "rust_analyzer", -- Rust
  "taplo", -- Toml
  "ts_ls", -- TypeScript
}

-- Native LSP activation already checks executables for table-form commands.
-- Function-form commands need an availability check before starting a client.
local function configure_optional_launchers()
  local java_markers = vim.lsp.config.jdtls.root_markers
  vim.lsp.config("jdtls", {
    root_dir = function(bufnr, on_dir)
      if vim.fn.executable("jdtls") == 1 then
        on_dir(vim.fs.root(bufnr, java_markers))
      end
    end,
  })

  -- Keep lspconfig's project detection and project-local npm launcher selection.
  local ts_root_dir = vim.lsp.config.ts_ls.root_dir
  vim.lsp.config("ts_ls", {
    root_dir = function(bufnr, on_dir)
      ts_root_dir(bufnr, function(root)
        local launcher = "typescript-language-server"
        local local_launcher = vim.fs.joinpath(root, "node_modules/.bin", launcher)
        if vim.fn.executable(local_launcher) == 1 or vim.fn.executable(launcher) == 1 then
          on_dir(root)
        end
      end)
    end,
  })
end

return {
  {
    "folke/neoconf.nvim",
    event = { "BufReadPre", "BufNewFile" },
    dependencies = { "neovim/nvim-lspconfig" },
    config = function()
      require("neoconf").setup()
    end,
  },
  {
    "williamboman/mason.nvim",
    cmd = {
      "Mason",
      "MasonInstall",
      "MasonUninstall",
      "MasonUninstallAll",
      "MasonLog",
      "MasonUpdate",
    },
    cond = not vim.g.vscode,
    config = function()
      require("mason").setup({
        ui = {
          icons = {
            package_installed = "✓",
            package_pending = "➜",
            package_uninstalled = "✗",
          },
        },
      })
    end,
  },
  {
    "williamboman/mason-lspconfig.nvim",
    event = { "BufReadPre", "BufNewFile" },
    cond = not vim.g.vscode,
    dependencies = {
      "neovim/nvim-lspconfig",
      "saghen/blink.cmp",
      "williamboman/mason.nvim",
    },
    config = function()
      local is_linux = vim.fn.has("linux") == 1
      local mason_lspconfig = require("mason-lspconfig")
      mason_lspconfig.setup({
        ensure_installed = is_linux and {} or servers,
        -- Keep a single startup path via native vim.lsp.enable
        automatic_enable = false,
      })

      if is_linux then
        configure_optional_launchers()
      end
      local common = require("config.lsp")
      -- Mason installs rust-analyzer, but rustaceanvim owns its LSP setup.
      local managed_servers = vim.tbl_filter(function(server)
        return server ~= "rust_analyzer"
      end, servers)
      for _, server in ipairs(managed_servers) do
        local options = {
          capabilities = common.capabilities,
          on_attach = common.on_attach,
        }
        if server == "lua_ls" then
          options.settings = common.lua_settings
        end
        vim.lsp.config(server, options)
      end
      vim.lsp.enable(managed_servers)

      vim.diagnostic.config({
        virtual_text = false,
        signs = true,
        underline = true,
        update_in_insert = false,
      })
    end,
  },
}
