local is_linux_ssh = vim.fn.has("linux") == 1 and vim.env.SSH_CONNECTION ~= nil

local options = {
  -- Use a dark colorscheme background
  background = "dark",
  -- Avoid overwriting existing files when writing
  backup = false,
  -- Do not create backups for temp directories
  backupskip = { "/tmp/*", "/private/tmp/*" },
  -- Keep yanks in Neovim when an SSH session has no local clipboard.
  clipboard = is_linux_ssh and "" or "unnamedplus",
  -- Hide the command line when not in use
  cmdheight = 0,
  -- Completion UI should show menu even with one match
  completeopt = { "menuone", "noselect" },
  -- Hide concealed text entirely (useful for Markdown)
  conceallevel = 0,
  -- Highlight the current line for easier tracking
  cursorline = true,
  -- Emphasize only the line number of the cursor line
  cursorlineopt = "number",
  -- Convert tabs to spaces
  expandtab = true,
  -- Force Neovim to append a trailing newline when writing files
  fixendofline = true,
  -- Hide fold column for built-in folding
  foldcolumn = "0",
  -- Start with most folds open
  foldlevel = 99,
  -- Start with folds open on new buffers
  foldlevelstart = 99,
  -- Enable folding by default
  foldenable = true,
  -- Prefer stable, built-in folding
  foldmethod = "indent",
  -- GUI font setting for GUIs like Neovide
  guifont = "UDEV Gothic NF:h17",
  -- Keep abandoned buffers loaded independently of window and tab page lifetimes
  hidden = true,
  -- Highlight search matches
  hlsearch = true,
  -- Ignore case when searching by default
  ignorecase = true,
  -- Show matches while typing a search pattern
  incsearch = true,
  -- Enable mouse support
  mouse = "a",
  -- Reduce trackpad/mouse scroll speed (default: ver:3,hor:6)
  mousescroll = "ver:1,hor:2",
  -- Show absolute line numbers
  number = true,
  -- Width of the number column
  numberwidth = 3,
  -- Popup menu height limit
  pumheight = 10,
  -- Show relative numbers
  relativenumber = true,
  -- Keep cursor away from top/bottom edges
  scrolloff = 2,
  -- Use Zsh for :! commands / terminal
  shell = "zsh",
  -- Number of spaces for each indent step
  shiftwidth = 2,
  -- Hide -- INSERT -- indicator (statusline handles it)
  showmode = false,
  -- Only show tabline when there are at least two tabs
  showtabline = 1,
  -- Keep cursor away from left/right edges
  sidescrolloff = 8,
  -- Always show the sign column
  signcolumn = "yes:2",
  -- Smart-case search (case-sensitive only when needed)
  smartcase = true,
  -- Maintain indentation on new lines
  smartindent = true,
  -- New splits open below the current window
  splitbelow = true,
  -- New splits open to the right
  splitright = true,
  -- Disable swap files
  swapfile = false,
  -- Display width for a literal <Tab>
  tabstop = 2,
  -- Enable truecolor support
  termguicolors = true,
  -- Mappings timeout length in ms (default: 1000)
  timeoutlen = 1000,
  -- Show file title in the window titlebar
  title = true,
  -- Persist undo history
  undofile = true,
  -- Faster CursorHold/diagnostic updates
  updatetime = 300,
  -- Use popup menu for :wildmenu completion
  wildoptions = "pum",
  -- Transparent floating window backgrounds
  winblend = 0,
  -- Enable line wrapping
  wrap = true,
  -- Do not keep extra backup files
  writebackup = false,
}

for k, v in pairs(options) do
  vim.opt[k] = v
end

-- Move left and right across lines
vim.opt.whichwrap = "b,s,h,l,<,>,[,],~"

-- Note: Avoid auto-changing CWD on BufEnter to reduce conflicts
