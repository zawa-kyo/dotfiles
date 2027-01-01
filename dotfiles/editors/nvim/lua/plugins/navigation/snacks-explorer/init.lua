local utils = require("config.utils")
local actions = require("plugins.navigation.snacks-explorer.actions")

if vim.g.vscode then
  utils.vscode_map("te", "workbench.action.toggleSidebarVisibility", "Toggle Explorer (VSCode)")
  utils.vscode_map("re", "workbench.action.toggleSidebarVisibility", "Show Explorer (VSCode)")
end

return {
  "folke/snacks.nvim",
  cond = not vim.g.vscode,
  opts = {
    explorer = {
      replace_netrw = false,
      trash = true,
    },
  },
  keys = {
    {
      "te",
      actions.toggle_explorer,
      desc = "Toggle explorer",
    },
    {
      "ge",
      actions.focus_explorer,
      desc = "Go to explorer or editor",
    },
    {
      "re",
      actions.reveal_in_explorer,
      desc = "Show or reveal in explorer",
    },
  },
}
