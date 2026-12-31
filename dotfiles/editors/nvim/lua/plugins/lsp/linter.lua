local TEXTLINT_CONFIG_FILES = {
  ".textlintrc",
  ".textlintrc.json",
  ".textlintrc.yaml",
  ".textlintrc.yml",
  ".textlintrc.js",
  ".textlintrc.cjs",
  ".textlintrc.mjs",
}

-- Avoid running global/Mason textlint in repos without a config, where it prints non-JSON errors.
local function has_textlint_config(bufname, root)
  local start_dir = vim.fs.dirname(bufname)
  local stop_dir = root and vim.fs.dirname(root) or nil
  local found = vim.fs.find(TEXTLINT_CONFIG_FILES, {
    path = start_dir,
    upward = true,
    stop = stop_dir,
  })
  return #found > 0
end

return function()
  local null_ls = require("null-ls")

  return {
    null_ls.builtins.diagnostics.textlint.with({
      runtime_condition = function(params)
        local utils = require("null-ls.utils")
        local root = utils.get_vcs_root() or utils.get_root()
        if not has_textlint_config(params.bufname, root) then
          return false
        end

        if vim.fn.executable("textlint") == 1 then
          return true
        end

        for dir in vim.fs.parents(params.bufname) do
          if vim.fn.executable(vim.fs.joinpath(dir, "node_modules", ".bin", "textlint")) == 1 then
            return true
          end
          if dir == root then
            break
          end
        end
        return false
      end,
    }),
  }
end
