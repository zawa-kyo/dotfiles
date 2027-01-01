return {
  "WilliamHsieh/overlook.nvim",
  -- Register WinClosed cleanup so native window closes also update popup stacks.
  opts = {},

  keys = {
    {
      "rD",
      function()
        require("overlook.api").peek_definition()
      end,
      desc = "Peek definition with Overlook",
    },
  },
}
