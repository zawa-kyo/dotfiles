local M = {}

local function by_trigger_then_name(a, b)
  local a_trigger, b_trigger = a.trigger:lower(), b.trigger:lower()
  if a_trigger == b_trigger then
    return a.name:lower() < b.name:lower()
  end
  return a_trigger < b_trigger
end

local function snippet_items(luasnip)
  -- available() resolves the filetypes at the cursor each time the picker opens.
  local available = luasnip.available(function(snippet)
    return snippet
  end)
  local items = {}
  for filetype, snippets in vim.spairs(available) do
    table.sort(snippets, by_trigger_then_name)
    for _, snippet in ipairs(snippets) do
      local label = ("[%d] %s - %s (%s) : %s"):format(
        #items + 1,
        snippet.trigger,
        snippet.name,
        filetype,
        snippet.description[1] or ""
      )
      items[#items + 1] = { text = label, snippet = snippet }
    end
  end
  return items
end

function M.search_snippets()
  local luasnip = require("luasnip")
  local items = snippet_items(luasnip)
  if #items == 0 then
    vim.notify("No available snippets", vim.log.levels.INFO)
    return
  end

  require("snacks").picker({
    title = "Snippets",
    items = items,
    format = "text",
    preview = "none",
    confirm = function(picker, item)
      if not item then
        return
      end
      picker:close()
      vim.schedule(function()
        vim.cmd("startinsert")
        luasnip.snip_expand(item.snippet)
      end)
    end,
  })
end

return M
