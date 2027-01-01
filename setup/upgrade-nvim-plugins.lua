-- Script mode propagates Lua errors to mise and does not load init.lua automatically.
vim.o.loadplugins = true
dofile(vim.fn.stdpath("config") .. "/init.lua")

local lazy = require("lazy")
lazy.update({ wait = true, show = false })

local has_errors = require("lazy.core.plugin").has_errors
for _, plugin in ipairs(lazy.plugins()) do
  assert(not has_errors(plugin), "Failed to update " .. plugin.name .. "; see the task output above")
end
