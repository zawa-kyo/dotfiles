if not vim.g.vscode then
  -- Highlighting is optional when the parser hasn't been built yet.
  pcall(vim.treesitter.start)
end
