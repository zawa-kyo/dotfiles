--------------------
-- Utils
--------------------

local utils = require("config.utils")
local opts = utils.getOpts
local keymap = utils.getKeymap

-- Remap space to leader key
keymap("", "<Space>", "<Nop>", opts("Nop"))
vim.g.mapleader = " "
vim.g.maplocalleader = " "

--------------------
-- Docs
--------------------

-- Modes:
--   normal_mode = 'n',
--   insert_mode = 'i',
--   visual_mode = 'v',
--   visual_block_mode = 'x',
--   term_mode = 't',
--   command_mode = 'c',
--
-- Prefix design (movement/navigation):
--   <leader>n … Create an editor object (buffer/window/tab page)
--   <leader>c … Close a container (window/tab page)
--   <leader>d … Delete an editor object (buffer)
--   <leader>tT… Toggle Todo views and presentation
--   <leader>w … Window layout path (resize/equalize/swap)
--   g*        … “Jump” semantics (jumplist/marks) — keep gp/gP
--   [j / ]j   … Jumplist movement
--   ] / [     … “Next / Previous” cycle UI (window/buffer/tab page/diagnostic/quickfix/loclist/…)
--   /         … Native forward search enhanced by nvim-hlslens
--   ?         … Tree-sitter range search handled in flash.nvim config
--   n/N       … Repeat native search with undo-glow and nvim-hlslens
--   Jab       … f/F/t/T behavior and J visible-text search are handled in jab.nvim config

require("config.keymaps.common")
require("config.keymaps.diagnostics")
require("config.keymaps.editing")
require("config.keymaps.escape")
require("config.keymaps.markdown")
require("config.keymaps.tuxedo")
