-- Deliberately sparse: the LazyVim floor is the keymap surface.
-- Constraint that must hold forever: never map bare <Esc> in terminal
-- mode (embedded TUIs with vim bindings need it raw).

-- Terminal escape is a DOUBLE Esc, which is what makes it safe: a single
-- Esc still reaches the embedded program untouched.
vim.keymap.set("t", "<Esc><Esc>", "<C-\\><C-n>", { silent = true, desc = "Terminal: exit to Normal mode" })

-- Visual J/K move the selection, re-indenting to the new context. This
-- costs visual-mode join (J) and keywordprg (K), both of which are
-- reachable from normal mode; moving a block is not.
vim.keymap.set("v", "J", ":m '>+1<CR>gv=gv", { silent = true, desc = "Move selection down" })
vim.keymap.set("v", "K", ":m '<-2<CR>gv=gv", { silent = true, desc = "Move selection up" })

-- Inside Rex, Ctrl-H/J/K/L move between Neovim splits and, at the edge of
-- Neovim, run `rex focus` to move to the Rex pane beside it.
if vim.env.REX_BLOCK then
  local function navigate(wincmd, direction)
    return function()
      local window = vim.api.nvim_get_current_win()
      vim.cmd.wincmd(wincmd)
      if vim.api.nvim_get_current_win() == window then
        vim.system({ "rex", "focus", direction })
      end
    end
  end
  vim.keymap.set("n", "<C-h>", navigate("h", "left"), { silent = true, desc = "Go to Left Window or Rex Pane" })
  vim.keymap.set("n", "<C-j>", navigate("j", "down"), { silent = true, desc = "Go to Lower Window or Rex Pane" })
  vim.keymap.set("n", "<C-k>", navigate("k", "up"), { silent = true, desc = "Go to Upper Window or Rex Pane" })
  vim.keymap.set("n", "<C-l>", navigate("l", "right"), { silent = true, desc = "Go to Right Window or Rex Pane" })
end
