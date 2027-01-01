return {
  "kylechui/nvim-surround",

  version = "*",
  event = "VeryLazy",

  opts = {
    surrounds = {
      l = {
        add = function()
          local target = vim.trim(vim.fn.getreg("+"))
          if target:match("^%S+$") then
            return { "[", "](" .. target .. ")" }
          end
        end,
      },
    },
  },
}
