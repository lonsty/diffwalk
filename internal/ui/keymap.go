package ui

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

// keyEntry is one row of the single keymap table. The same entry feeds the
// footer hints (HintKey + Short), the help page (Keys + Long + Notes), the
// --help output (Usage) and the README key tables (ReadmeKeys + Long), so a
// key's name and wording cannot drift between those places. Adding or
// renaming a key means editing this table (and the handler) only.
type keyEntry struct {
	// ID is the stable identifier used by page hints and tests.
	ID string
	// HelpSec is the help-page section the entry is listed under; "" means it
	// is not listed on the help page.
	HelpSec string
	// ReadmeSec is the README section the entry is listed under; "" means it
	// is not listed in README.
	ReadmeSec string
	// Keys is the key column shown in the help page and --help (e.g. "⏎ l →").
	Keys string
	// ReadmeKeys overrides the README key column (markdown, e.g. "`Enter` / `l`");
	// empty means the key column is `Keys` wrapped in backticks.
	ReadmeKeys string
	// HintKey is the footer keycap form; empty falls back to Keys.
	HintKey string
	// Short is the footer description. Empty means the entry is not used in
	// footer hints.
	Short string
	// Long is the description used by the help page, --help and README.
	Long string
	// Notes are continuation lines shown under the entry on the help page.
	Notes []string
	// Usage marks entries that appear in the --help key list.
	Usage bool
	// Ctx is the page dispatch context this entry's bindings handle (ctxNone
	// for entries without page key dispatch: help, back ladder, text input,
	// quick actions and mouse entries).
	Ctx keyContext
	// Bindings maps the canonical tea.KeyMsg.String() keys this entry handles
	// to the page action method. The same table row is both the copy and the
	// dispatch source.
	Bindings []keyBinding
}

// keyContext identifies the page key dispatch table an entry belongs to.
type keyContext int

const (
	ctxNone keyContext = iota
	ctxTree
	ctxDiff
	ctxPicker
	ctxRepo
	ctxClaude
	ctxComments
)

// keyBinding maps one set of canonical key strings to the action that handles
// them. The action receives the pressed canonical key so multi-key entries
// (e.g. up/down, g/G, n/N) can branch inside one method.
type keyBinding struct {
	Keys []string
	Run  func(m model, k string) (tea.Model, tea.Cmd)
}

// Help sections, in the order the help page shows them.
const (
	secNav      = "navigation"
	secTree     = "tree"
	secRepo     = "repo picker"
	secPicker   = "ref picker"
	secDiff     = "diff"
	secEditor   = "comment editor"
	secClaude   = "claude sessions"
	secComments = "comments"
	secHelp     = "help"
	secMouse    = "mouse"
	secRepoStat = "repo status"
)

// README sections, in the order the README Keys section shows them.
const (
	rmNav      = "navigation"
	rmRepo     = "repo picker"
	rmTree     = "tree"
	rmDiff     = "diff"
	rmEditor   = "editor"
	rmClaude   = "claude"
	rmComments = "comments"
	rmPicker   = "picker"
	rmHelp     = "help"
	rmMouse    = "mouse"
)

// bindKey returns a single binding for a list of canonical keys.
func bindKey(run func(model, string) (tea.Model, tea.Cmd), keys ...string) keyBinding {
	return keyBinding{Keys: keys, Run: run}
}

// keymap is the single source of key-cap copy and page key dispatch. Every
// footer hint, help-page row, --help entry, README key row and page key
// handler is derived from it.
var keymap = []keyEntry{
	// ---- navigation (shared by every page) ----
	{ID: "back", HelpSec: secNav, ReadmeSec: rmNav, Keys: "esc q", ReadmeKeys: "`Esc` / `q`", HintKey: "esc", Short: "back", Long: "back one level: clear search/filter, close help, diff to its opener (tree or comments overview), tree to repository list, quit at the top level", Usage: true},

	// ---- shared text-input editing (every filter/search box) ----
	{ID: "input-edit", HelpSec: secNav, ReadmeSec: rmNav, Keys: "← → home end", ReadmeKeys: "`←` `→` / `Home` `End` / `Ctrl+A` `Ctrl+E`", Long: "while typing in a filter or search box: move inside the text (Home/End, Ctrl+A/Ctrl+E), move by word (Ctrl+←/→, Alt+←/→ or Alt+B/F), Backspace/Delete/Ctrl+D remove a character, Ctrl+W/Alt+Backspace delete the previous word, Alt+Delete deletes the next word, Ctrl+U clears to the line start; Enter keeps the query and records it in the input's history ($DIFFWALK_HOME/history.json, kept across restarts), Esc clears it without recording; ↑/↓ browse committed queries (↑ older, ↓ newer, restoring the draft past the newest; editing the text starts a new draft; not the : line-number input)", Notes: []string{"  (in the ref picker, Backspace removes the character before the cursor)"}, Usage: true},

	// ---- tree ----
	{ID: "tree-move", HelpSec: secTree, ReadmeSec: rmTree, Keys: "↑↓ j k", ReadmeKeys: "`↑` `↓` / `k` `j`", HintKey: "↑↓", Short: "move", Long: "move between rows", Usage: true, Ctx: ctxTree, Bindings: []keyBinding{bindKey(model.treeMove, "up", "k", "down", "j")}},
	{ID: "tree-open", HelpSec: secTree, ReadmeSec: rmTree, Keys: "⏎ l →", ReadmeKeys: "`Enter` / `l` / `→`", HintKey: "⏎", Short: "open", Long: "open the diff, or expand a directory", Usage: true, Ctx: ctxTree, Bindings: []keyBinding{bindKey(model.treeOpen, "enter", "l", "right")}},
	{ID: "tree-back", HelpSec: secTree, ReadmeSec: rmTree, Keys: "←", ReadmeKeys: "`←`", Long: "collapse the directory, or go to its parent", Usage: true, Ctx: ctxTree, Bindings: []keyBinding{bindKey(model.treeBack, "left")}},
	{ID: "tree-reviewed", HelpSec: secTree, ReadmeSec: rmTree, Keys: "space", ReadmeKeys: "`Space`", HintKey: "Space", Short: "reviewed", Long: "toggle reviewed (on a directory: fold it)", Usage: true, Ctx: ctxTree, Bindings: []keyBinding{bindKey(model.treeReviewed, " ")}},
	{ID: "tree-review-all", HelpSec: secTree, ReadmeSec: rmTree, Keys: "V", ReadmeKeys: "`V`", Long: "toggle all files reviewed (mark every file in the change set, or clear all marks)", Usage: true, Ctx: ctxTree, Bindings: []keyBinding{bindKey(model.treeReviewedAll, "V")}},
	{ID: "tree-half-down", HelpSec: secTree, ReadmeSec: rmTree, Keys: "ctrl+d pgdown", ReadmeKeys: "`Ctrl+D` / `PgDn`", Long: "half page down", Usage: true, Ctx: ctxTree, Bindings: []keyBinding{bindKey(model.treeHalfPage, "ctrl+d", "pgdown")}},
	{ID: "tree-half-up", HelpSec: secTree, ReadmeSec: rmTree, Keys: "ctrl+u pgup", ReadmeKeys: "`Ctrl+U` / `PgUp`", Long: "half page up", Usage: true, Ctx: ctxTree, Bindings: []keyBinding{bindKey(model.treeHalfPage, "ctrl+u", "pgup")}},
	{ID: "tree-fold", HelpSec: secTree, ReadmeSec: rmTree, Keys: "tab", ReadmeKeys: "`Tab`", Long: "fold or unfold the current directory", Usage: true, Ctx: ctxTree, Bindings: []keyBinding{bindKey(model.treeFold, "tab")}},
	{ID: "tree-expand-all", HelpSec: secTree, ReadmeSec: rmTree, Keys: "shift+↓ shift+↑", ReadmeKeys: "`Shift+↓` / `Shift+↑`", Long: "expand all / collapse all", Usage: true, Ctx: ctxTree, Bindings: []keyBinding{bindKey(model.treeExpandAll, "shift+tab", "shift+up", "shift+down")}},
	{ID: "tree-goto", HelpSec: secTree, ReadmeSec: rmTree, Keys: "g G", ReadmeKeys: "`g` / `G`", Long: "first / last row", Usage: true, Ctx: ctxTree, Bindings: []keyBinding{bindKey(model.treeGoto, "home", "g", "end", "G")}},
	{ID: "tree-low-attention", HelpSec: secTree, ReadmeSec: rmTree, Keys: "a", ReadmeKeys: "`a`", Long: "include low-attention files", Usage: true, Ctx: ctxTree, Bindings: []keyBinding{bindKey(model.treeLowAttention, "a")}},
	{ID: "tree-review-filter", HelpSec: secTree, ReadmeSec: rmTree, Keys: "u U", ReadmeKeys: "`u` / `U`", Long: "filter files by review state: all / unreviewed / reviewed / commented / outdated / bookmarked (U cycles backwards)", Notes: []string{"  (commented: files with any comment, including resolved and outdated)", "  (outdated: files with at least one outdated comment)", "  (bookmarked: files with at least one bookmark of the current scope)"}, Usage: true, Ctx: ctxTree, Bindings: []keyBinding{bindKey(model.treeReviewedFilter, "u", "U")}},
	{ID: "tree-sort", HelpSec: secTree, ReadmeSec: rmTree, Keys: "o O", ReadmeKeys: "`o` / `O`", HintKey: "o", Short: "sort", Long: "cycle file sort: name / changes / status / low / reviewed / unreviewed (O cycles backwards)", Usage: true, Ctx: ctxTree, Bindings: []keyBinding{bindKey(model.treeSortKey, "o", "O")}},
	{ID: "tree-filter", HelpSec: secTree, ReadmeSec: rmTree, Keys: "/", ReadmeKeys: "`/`", Long: "filter files by path: space-separated terms all match (AND), !term excludes; type to filter, Enter keeps, Esc clears", Usage: true, Ctx: ctxTree, Bindings: []keyBinding{bindKey(model.treeStartFilter, "/")}},
	{ID: "tree-next-unreviewed", HelpSec: secTree, ReadmeSec: rmTree, Keys: "n N", ReadmeKeys: "`n` / `N`", Long: "jump to the next / previous unreviewed file (wraps)", Usage: true, Ctx: ctxTree, Bindings: []keyBinding{bindKey(model.treeNextUnreviewed, "n", "N")}},
	{ID: "tree-ignore", HelpSec: secTree, ReadmeSec: rmTree, Keys: "I", ReadmeKeys: "`I`", Long: "generate default ignore config (press twice to confirm; never overwrites an existing one)", Usage: true, Ctx: ctxTree, Bindings: []keyBinding{bindKey(model.treeIgnore, "I")}},
	{ID: "tree-ignore-whitespace", HelpSec: secTree, ReadmeSec: rmTree, Keys: "W", ReadmeKeys: "`W`", HintKey: "W", Short: "whitespace", Long: "toggle ignoring whitespace-only changes (reloads the change list)", Usage: true, Ctx: ctxTree, Bindings: []keyBinding{bindKey(model.treeIgnoreWhitespace, "W")}},
	{ID: "tree-quick", HelpSec: secTree, ReadmeSec: rmTree, Keys: "¹ ²", ReadmeKeys: "`1`–`2`", Long: "tree header quick buttons: baseline to working tree, last n commits", Notes: []string{"  (²: type n and Enter, first digit overwrites, double-click applies current n)"}, Usage: true},
	{ID: "tree-refs", HelpSec: secTree, ReadmeSec: rmTree, Keys: "b h", ReadmeKeys: "`b` / `h`", HintKey: "b/h", Short: "refs", Long: "choose base / head ref", Usage: true, Ctx: ctxTree, Bindings: []keyBinding{bindKey(model.treePickRef, "b", "h")}},
	{ID: "tree-compare", HelpSec: secTree, ReadmeSec: rmTree, Keys: "c", ReadmeKeys: "`c`", HintKey: "c", Short: "compare", Long: "switch compare mode (2-dot direct / 3-dot from merge-base)", Usage: true, Ctx: ctxTree, Bindings: []keyBinding{bindKey(model.treeCompare, "c")}},
	{ID: "tree-comments", HelpSec: secTree, ReadmeSec: rmTree, Keys: "C", ReadmeKeys: "`C`", HintKey: "C", Short: "comments", Long: "open the comments overview (all threads in the range, jump/resolve/delete)", Usage: true, Ctx: ctxTree, Bindings: []keyBinding{bindKey(model.treeComments, "C")}},
	{ID: "tree-export", HelpSec: secTree, ReadmeSec: rmTree, Keys: "y", ReadmeKeys: "`y`", Long: "export open comments to clipboard and .git/diffwalk/comments.md", Usage: true, Ctx: ctxTree, Bindings: []keyBinding{bindKey(model.treeExport, "y")}},
	{ID: "tree-send", HelpSec: secTree, ReadmeSec: rmTree, Keys: "Y", ReadmeKeys: "`Y`", Long: "send open comments to a running Claude Code session", Usage: true, Ctx: ctxTree, Bindings: []keyBinding{bindKey(model.treeSend, "Y")}},
	{ID: "tree-reload", HelpSec: secTree, ReadmeSec: rmTree, Keys: "r", ReadmeKeys: "`r`", Long: "reload change list", Usage: true, Ctx: ctxTree, Bindings: []keyBinding{bindKey(model.treeReload, "r")}},
	{ID: "tree-fetch", HelpSec: secTree, ReadmeSec: rmTree, Keys: "R", ReadmeKeys: "`R`", Long: "fetch from all remotes (non-interactive) and refresh refs", Usage: true, Ctx: ctxTree, Bindings: []keyBinding{bindKey(model.treeFetch, "R")}},
	{ID: "tree-esc", HelpSec: secTree, ReadmeSec: rmTree, Keys: "esc q", ReadmeKeys: "`Esc` / `q`", Long: "back one level: clear the path filter, or back to the repository list (when opened from it), otherwise quit", Usage: true},
	{ID: "tree-help", Keys: "?", ReadmeKeys: "`?`", HintKey: "?", Short: "help", Long: "show the keymap", Usage: false},
	// Footer-only variants for the tree's low-attention toggle: same key and
	// action, the description switches with the current visibility state.
	{ID: "tree-show-hidden", HintKey: "a", Short: "show hidden"},
	{ID: "tree-hide-hidden", HintKey: "a", Short: "hide hidden"},
	// Footer-only context hints for the quick-bar n input.
	{ID: "tree-input-n", HintKey: "type n", Short: "overwrites"},
	{ID: "tree-input-apply", HintKey: "⏎", Short: "apply"},
	{ID: "tree-input-cancel", HintKey: "esc", Short: "cancel"},
	// Footer-only variants for the tree's review-state filter: the
	// description names the current filter state.
	{ID: "tree-review-filter-state", HintKey: "u", Short: "filter"},
	// Footer-only context hints for the tree path filter input.
	{ID: "filter-type", HintKey: "type", Short: "to filter"},
	{ID: "filter-backspace", HintKey: "⌫", Short: "delete"},
	{ID: "filter-keep", HintKey: "⏎", Short: "keep"},
	{ID: "filter-clear", HintKey: "esc", Short: "clear"},

	// ---- repository picker ----
	{ID: "repo-move", HelpSec: secRepo, ReadmeSec: rmRepo, Keys: "↑↓ j k", ReadmeKeys: "`↑` `↓` / `k` `j`", HintKey: "↑↓", Short: "move", Long: "move between repositories", Usage: true, Ctx: ctxRepo, Bindings: []keyBinding{bindKey(model.repoMove, "up", "k", "down", "j")}},
	{ID: "repo-half-down", HelpSec: secRepo, ReadmeSec: rmRepo, Keys: "ctrl+d pgdown", ReadmeKeys: "`Ctrl+D` / `PgDn`", Long: "half page down", Usage: true, Ctx: ctxRepo, Bindings: []keyBinding{bindKey(model.repoHalfPage, "ctrl+d", "pgdown")}},
	{ID: "repo-half-up", HelpSec: secRepo, ReadmeSec: rmRepo, Keys: "ctrl+u pgup", ReadmeKeys: "`Ctrl+U` / `PgUp`", Long: "half page up", Usage: true, Ctx: ctxRepo, Bindings: []keyBinding{bindKey(model.repoHalfPage, "ctrl+u", "pgup")}},
	{ID: "repo-open", HelpSec: secRepo, ReadmeSec: rmRepo, Keys: "⏎ l →", ReadmeKeys: "`Enter` / `l` / `→`", HintKey: "⏎", Short: "open", Long: "open the repository, or expand a group directory", Usage: true, Ctx: ctxRepo, Bindings: []keyBinding{bindKey(model.repoOpen, "enter", "l", "right")}},
	{ID: "repo-back", HelpSec: secRepo, ReadmeSec: rmRepo, Keys: "h ←", ReadmeKeys: "`h` / `←`", Long: "collapse the group directory, or go to its parent", Usage: true, Ctx: ctxRepo, Bindings: []keyBinding{bindKey(model.repoBack, "h", "left")}},
	{ID: "repo-fold", HelpSec: secRepo, ReadmeSec: rmRepo, Keys: "tab space", ReadmeKeys: "`Tab` / `Space`", HintKey: "Tab", Short: "fold", Long: "fold or unfold a group directory", Usage: true, Ctx: ctxRepo, Bindings: []keyBinding{bindKey(model.repoFold, "tab", " ")}},
	{ID: "repo-expand-all", HelpSec: secRepo, ReadmeSec: rmRepo, Keys: "shift+↓ shift+↑", ReadmeKeys: "`Shift+↓` / `Shift+↑`", Long: "expand all / collapse all", Usage: true, Ctx: ctxRepo, Bindings: []keyBinding{bindKey(model.repoExpandAll, "shift+down", "shift+up")}},
	{ID: "repo-goto", HelpSec: secRepo, ReadmeSec: rmRepo, Keys: "g G", ReadmeKeys: "`g` / `G`", Long: "first / last row", Usage: true, Ctx: ctxRepo, Bindings: []keyBinding{bindKey(model.repoGoto, "home", "g", "end", "G")}},
	{ID: "repo-filter", HelpSec: secRepo, ReadmeSec: rmRepo, Keys: "/", ReadmeKeys: "`/`", HintKey: "/", Short: "filter", Long: "filter repositories by name or path: space-separated terms all match (AND), !term excludes; type to filter, Enter keeps, Esc clears", Usage: true, Ctx: ctxRepo, Bindings: []keyBinding{bindKey(model.repoStartFilter, "/")}},
	{ID: "repo-rescan", HelpSec: secRepo, ReadmeSec: rmRepo, Keys: "r", ReadmeKeys: "`r`", HintKey: "r", Short: "rescan", Long: "rescan repositories", Usage: true, Ctx: ctxRepo, Bindings: []keyBinding{bindKey(model.repoRescan, "r")}},
	{ID: "repo-help", HelpSec: secRepo, ReadmeSec: rmRepo, Keys: "?", ReadmeKeys: "`?`", HintKey: "?", Short: "help", Long: "show the keymap", Usage: false},
	{ID: "repo-quit", HelpSec: secRepo, ReadmeSec: rmRepo, Keys: "esc q", ReadmeKeys: "`Esc` / `q`", HintKey: "q", Short: "quit", Long: "quit the program (clears a kept filter first)", Usage: true},

	// ---- ref picker ----
	{ID: "picker-move", HelpSec: secPicker, ReadmeSec: rmPicker, Keys: "↑↓ j k", ReadmeKeys: "`↑` `↓` / `k` `j`", HintKey: "↑↓", Short: "move", Long: "move within the focused column", Usage: true, Ctx: ctxPicker, Bindings: []keyBinding{bindKey(model.pickerMove, "up", "k", "down", "j")}},
	{ID: "picker-half-down", HelpSec: secPicker, ReadmeSec: rmPicker, Keys: "ctrl+d pgdown", ReadmeKeys: "`Ctrl+D` / `PgDn`", Long: "half page down in the focused column", Usage: true, Ctx: ctxPicker, Bindings: []keyBinding{bindKey(model.pickerHalfPage, "ctrl+d", "pgdown")}},
	{ID: "picker-half-up", HelpSec: secPicker, ReadmeSec: rmPicker, Keys: "ctrl+u pgup", ReadmeKeys: "`Ctrl+U` / `PgUp`", Long: "half page up in the focused column", Usage: true, Ctx: ctxPicker, Bindings: []keyBinding{bindKey(model.pickerHalfPage, "ctrl+u", "pgup")}},
	{ID: "picker-goto", HelpSec: secPicker, ReadmeSec: rmPicker, Keys: "g G", ReadmeKeys: "`g` / `G`", Long: "first / last row", Usage: true, Ctx: ctxPicker, Bindings: []keyBinding{bindKey(model.pickerGoto, "g", "home", "G", "end")}},
	{ID: "picker-column", HelpSec: secPicker, ReadmeSec: rmPicker, Keys: "tab ← →", ReadmeKeys: "`Tab` / `←` / `→` / `l`", HintKey: "Tab", Short: "column", Long: "switch column (opens focused on commits)", Usage: true, Ctx: ctxPicker, Bindings: []keyBinding{bindKey(model.pickerColumn, "tab", "left", "right", "l")}},
	{ID: "picker-search", HelpSec: secPicker, ReadmeSec: rmPicker, Keys: "/", ReadmeKeys: "`/`", HintKey: "/", Short: "search", Long: "fuzzy search branches (type to filter, Enter keeps, Esc clears; Enter again picks)", Usage: true, Ctx: ctxPicker, Bindings: []keyBinding{bindKey(model.pickerSearch, "/")}},
	{ID: "picker-pick", HelpSec: secPicker, ReadmeSec: rmPicker, Keys: "⏎", ReadmeKeys: "`Enter`", HintKey: "⏎", Short: "pick", Long: "pick the branch or commit under the cursor", Usage: true, Ctx: ctxPicker, Bindings: []keyBinding{bindKey(model.pickerPick, "enter")}},
	{ID: "picker-side", HelpSec: secPicker, ReadmeSec: rmPicker, Keys: "b h", ReadmeKeys: "`b` / `h`", HintKey: "b/h", Short: "end", Long: "switch between base and head", Usage: true, Ctx: ctxPicker, Bindings: []keyBinding{bindKey(model.pickerEnd, "b", "h")}},
	{ID: "picker-reload", HelpSec: secPicker, ReadmeSec: rmPicker, Keys: "r", ReadmeKeys: "`r`", HintKey: "r", Short: "reload", Long: "reload branches and the current branch's commits", Usage: true, Ctx: ctxPicker, Bindings: []keyBinding{bindKey(model.pickerReload, "r")}},
	{ID: "picker-cancel", HelpSec: secPicker, ReadmeSec: rmPicker, Keys: "esc q", ReadmeKeys: "`Esc` / `q`", HintKey: "esc", Short: "cancel", Long: "back to the tree (leaves search first)", Usage: true},
	{ID: "picker-backspace", ReadmeSec: rmPicker, Keys: "backspace", ReadmeKeys: "`Backspace`", Long: "delete the character before the cursor (the shared input editing keys in Navigation also work)", Usage: false},

	// ---- diff ----
	{ID: "diff-move", HelpSec: secDiff, ReadmeSec: rmDiff, Keys: "↑↓ j k", ReadmeKeys: "`↑` `↓` / `k` `j`", HintKey: "↑↓", Short: "move", Long: "move the line cursor", Usage: true, Ctx: ctxDiff, Bindings: []keyBinding{bindKey(model.diffMove, "down", "j", "up", "k")}},
	{ID: "diff-half-down", HelpSec: secDiff, ReadmeSec: rmDiff, Keys: "space ctrl+d", ReadmeKeys: "`Space` / `Ctrl+D` / `PgDn`", Long: "half page down", Usage: true, Ctx: ctxDiff, Bindings: []keyBinding{bindKey(model.diffHalfDown, "ctrl+d", "pgdown", " ")}},
	{ID: "diff-half-up", HelpSec: secDiff, ReadmeSec: rmDiff, Keys: "ctrl+u pgup", ReadmeKeys: "`Ctrl+U` / `PgUp`", Long: "half page up", Usage: true, Ctx: ctxDiff, Bindings: []keyBinding{bindKey(model.diffHalfUp, "ctrl+u", "pgup")}},
	{ID: "diff-goto", HelpSec: secDiff, ReadmeSec: rmDiff, Keys: "g G", ReadmeKeys: "`g` / `G`", Long: "top / bottom", Usage: true, Ctx: ctxDiff, Bindings: []keyBinding{bindKey(model.diffGoto, "g", "home", "G", "end")}},
	{ID: "diff-goto-line", HelpSec: secDiff, ReadmeSec: rmDiff, Keys: ":", ReadmeKeys: "`:`", Long: "jump to a line by file line number (new side first, then old side)", Usage: true, Ctx: ctxDiff, Bindings: []keyBinding{bindKey(model.diffStartJump, ":")}},
	{ID: "diff-scroll-left", HelpSec: secDiff, ReadmeSec: rmDiff, Keys: "shift+←", ReadmeKeys: "`Shift+←`", Long: "scroll long diff lines left", Usage: true, Ctx: ctxDiff, Bindings: []keyBinding{bindKey(model.diffScrollLeft, "shift+left")}},
	{ID: "diff-scroll-right", HelpSec: secDiff, ReadmeSec: rmDiff, Keys: "shift+→", ReadmeKeys: "`Shift+→`", Long: "scroll long diff lines right", Usage: true, Ctx: ctxDiff, Bindings: []keyBinding{bindKey(model.diffScrollRight, "shift+right")}},
	{ID: "diff-hunk", HelpSec: secDiff, ReadmeSec: rmDiff, Keys: "[ ]", ReadmeKeys: "`[` / `]`", Long: "previous / next hunk (notices at the first / last hunk or when the file has no hunks)", Usage: true, Ctx: ctxDiff, Bindings: []keyBinding{bindKey(model.diffHunk, "]", "[")}},
	{ID: "diff-search", HelpSec: secDiff, ReadmeSec: rmDiff, Keys: "/", ReadmeKeys: "`/`", Long: "search in diff: space-separated terms all match a line (AND), !term excludes; type to search, Enter keeps, Esc clears; when the diff has no match, Enter searches the whole file", Usage: true, Ctx: ctxDiff, Bindings: []keyBinding{bindKey(model.diffStartSearch, "/")}},
	{ID: "diff-search-nav", HelpSec: secDiff, ReadmeSec: rmDiff, Keys: "n N", ReadmeKeys: "`n` / `N`", Long: "next / previous search match (no-op without an active search match)", Usage: true, Ctx: ctxDiff, Bindings: []keyBinding{bindKey(model.diffSearchNav, "n", "N")}},
	{ID: "diff-file-nav", HelpSec: secDiff, ReadmeSec: rmDiff, Keys: "J K", ReadmeKeys: "`J` / `K`", Long: "next / previous file", Usage: true, Ctx: ctxDiff, Bindings: []keyBinding{bindKey(model.diffFileNav, "J", "K")}},
	{ID: "diff-full", HelpSec: secDiff, ReadmeSec: rmDiff, Keys: "f", ReadmeKeys: "`f`", Long: "whole file vs changed hunks", Usage: true, Ctx: ctxDiff, Bindings: []keyBinding{bindKey(model.diffFullKey, "f")}},
	{ID: "diff-layout", HelpSec: secDiff, ReadmeSec: rmDiff, Keys: "s", ReadmeKeys: "`s`", HintKey: "s", Short: "layout", Long: "cycle diff layout: auto / unified / split", Usage: true, Ctx: ctxDiff, Bindings: []keyBinding{bindKey(model.diffLayoutKey, "s")}},
	{ID: "diff-whitespace", HelpSec: secDiff, ReadmeSec: rmDiff, Keys: "w", ReadmeKeys: "`w`", HintKey: "w", Short: "whitespace", Long: "toggle ignoring whitespace-only changes", Usage: true, Ctx: ctxDiff, Bindings: []keyBinding{bindKey(model.diffWhitespaceKey, "w")}},
	{ID: "diff-reviewed", HelpSec: secDiff, ReadmeSec: rmDiff, Keys: "v", ReadmeKeys: "`v`", HintKey: "v", Short: "reviewed", Long: "mark the current file reviewed / unreviewed", Usage: true, Ctx: ctxDiff, Bindings: []keyBinding{bindKey(model.diffReviewedKey, "v")}},
	{ID: "diff-review-all", HelpSec: secDiff, ReadmeSec: rmDiff, Keys: "V", ReadmeKeys: "`V`", Long: "toggle all files reviewed (mark every file in the change set, or clear all marks)", Usage: true, Ctx: ctxDiff, Bindings: []keyBinding{bindKey(model.diffReviewedAll, "V")}},
	{ID: "diff-comment", HelpSec: secDiff, ReadmeSec: rmDiff, Keys: "i", ReadmeKeys: "`i`", HintKey: "i", Short: "comment", Long: "comment on the current line (or double-click an uncommented line; double-clicking a commented line toggles its fold)", Usage: true, Ctx: ctxDiff, Bindings: []keyBinding{bindKey(model.diffComment, "i")}},
	{ID: "diff-outdated", HelpSec: secDiff, ReadmeSec: rmDiff, Keys: "m", ReadmeKeys: "`m`", HintKey: "m", Short: "outdated", Long: "outdated mode: process outdated comments in this file (move/click pre-attach, Enter attach, } next { prev, x resolve (stays), d delete)", Ctx: ctxDiff, Bindings: []keyBinding{bindKey(model.diffOutdatedKey, "m")}, Notes: []string{
		"  (bottom info card shows id, original line quote and comment text; resolved stay with the ✓ resolved marker)",
		"  (mouse: wheel scroll, click pre-attach dashed preview, double-click attach)",
	}, Usage: true},
	{ID: "diff-reply", HelpSec: secDiff, ReadmeSec: rmDiff, Keys: "a", ReadmeKeys: "`a`", HintKey: "a", Short: "reply", Long: "reply to the comment thread on the current line", Usage: true, Ctx: ctxDiff, Bindings: []keyBinding{bindKey(model.diffReply, "a")}},
	{ID: "diff-reload", HelpSec: secDiff, ReadmeSec: rmDiff, Keys: "r", ReadmeKeys: "`r`", Long: "reload the current file and recheck comment state", Usage: true, Ctx: ctxDiff, Bindings: []keyBinding{bindKey(model.diffReload, "r")}},
	{ID: "diff-comment-nav", HelpSec: secDiff, ReadmeSec: rmDiff, Keys: "} {", ReadmeKeys: "`}` / `{`", Long: "next / previous comment in the file (unfolds a folded comment)", Usage: true, Ctx: ctxDiff, Bindings: []keyBinding{bindKey(model.diffCommentNav, "}", "{")}},
	{ID: "diff-fold", HelpSec: secDiff, ReadmeSec: rmDiff, Keys: "z", ReadmeKeys: "`z`", Long: "fold all comments in the file / unfold all (double-click a commented line or card for one; folded comments leave no extra row and highlight the code line)", Usage: true, Ctx: ctxDiff, Bindings: []keyBinding{bindKey(model.diffFold, "z")}},
	{ID: "diff-resolve", HelpSec: secDiff, ReadmeSec: rmDiff, Keys: "x", ReadmeKeys: "`x`", Long: "mark the comment under the cursor resolved / reopened", Usage: true, Ctx: ctxDiff, Bindings: []keyBinding{bindKey(model.diffResolve, "x")}},
	{ID: "diff-delete", HelpSec: secDiff, ReadmeSec: rmDiff, Keys: "d", ReadmeKeys: "`d`", Long: "delete the comment under the cursor (press twice to confirm)", Usage: true, Ctx: ctxDiff, Bindings: []keyBinding{bindKey(model.diffDelete, "d")}},
	{ID: "diff-export", HelpSec: secDiff, ReadmeSec: rmDiff, Keys: "y", ReadmeKeys: "`y`", HintKey: "y", Short: "export", Long: "export open comments to clipboard and .git/diffwalk/comments.md", Usage: true, Ctx: ctxDiff, Bindings: []keyBinding{bindKey(model.diffExport, "y")}},
	{ID: "diff-send", HelpSec: secDiff, ReadmeSec: rmDiff, Keys: "Y", ReadmeKeys: "`Y`", HintKey: "Y", Short: "send", Long: "send open comments to a running Claude Code session", Usage: true, Ctx: ctxDiff, Bindings: []keyBinding{bindKey(model.diffSend, "Y")}},
	{ID: "diff-copy-line", HelpSec: secDiff, ReadmeSec: rmDiff, Keys: "C", ReadmeKeys: "`C`", HintKey: "C", Short: "copy", Long: "copy the current code line to the clipboard", Usage: true, Ctx: ctxDiff, Bindings: []keyBinding{bindKey(model.diffCopyLine, "C")}},
	{ID: "diff-copy-anchor", HelpSec: secDiff, ReadmeSec: rmDiff, Keys: "1 2 3", ReadmeKeys: "`1` / `2` / `3`", Long: "copy to the clipboard: 1 the code line (same as C), 2 the anchor path:line, 3 the file path", Usage: true, Ctx: ctxDiff, Bindings: []keyBinding{bindKey(model.diffCopyAnchor, "1", "2", "3")}},
	{ID: "diff-copy-hunk", HelpSec: secDiff, ReadmeSec: rmDiff, Keys: "H", ReadmeKeys: "`H`", Long: "copy the raw unified diff of the hunk under the cursor to the clipboard", Usage: true, Ctx: ctxDiff, Bindings: []keyBinding{bindKey(model.diffCopyHunk, "H")}},
	{ID: "diff-copy-diff", HelpSec: secDiff, ReadmeSec: rmDiff, Keys: "D", ReadmeKeys: "`D`", Long: "copy the current file's full raw diff to the clipboard", Usage: true, Ctx: ctxDiff, Bindings: []keyBinding{bindKey(model.diffCopyFileDiff, "D")}},
	{ID: "diff-bookmark", HelpSec: secDiff, ReadmeSec: rmDiff, Keys: "B", ReadmeKeys: "`B`", Long: "toggle a bookmark on the current line (persisted per review scope; bookmarked rows show a marker; the footer B hint shows the file's bookmark count)", Usage: true, Ctx: ctxDiff, Bindings: []keyBinding{bindKey(model.diffBookmarkKey, "B")}},
	{ID: "diff-bookmark-next", HelpSec: secDiff, ReadmeSec: rmDiff, Keys: "'", ReadmeKeys: "`'`", Long: "jump to the next bookmark (path, line order, wraps; opens the file when needed)", Usage: true, Ctx: ctxDiff, Bindings: []keyBinding{bindKey(model.diffBookmarkNext, "'")}},
	// Footer-only variant of the bookmark toggle: the description carries the
	// current file's bookmark count when it has any.
	{ID: "diff-bookmark-state", HintKey: "B", Short: "bookmark"},
	{ID: "diff-counts-note", HelpSec: secDiff, Keys: "", Long: "  counts: open / resolved / outdated are exclusive; tree: !N = file outdated, footer: current file"},
	{ID: "diff-compare", ReadmeSec: rmDiff, Keys: "c", ReadmeKeys: "`c`", Long: "switch compare mode and return to the tree (or the comments overview when the diff was opened from it)", Usage: false, Ctx: ctxDiff, Bindings: []keyBinding{bindKey(model.diffCompare, "c")}},
	{ID: "diff-refs", ReadmeSec: rmDiff, Keys: "b h", ReadmeKeys: "`b` / `h`", Long: "choose base / head ref and return to the tree", Usage: false, Ctx: ctxDiff, Bindings: []keyBinding{bindKey(model.diffPickRef, "b", "h")}},
	{ID: "diff-esc", HelpSec: secDiff, ReadmeSec: rmDiff, Keys: "esc q", ReadmeKeys: "`Esc` / `q`", Long: "back one level: clear the search query, then return to the tree (or to the comments overview when the diff was opened from it)", Usage: true},
	{ID: "diff-help", Keys: "?", ReadmeKeys: "`?`", HintKey: "?", Short: "help", Long: "show the keymap", Usage: false},
	// Footer-only context hints for the diff page's modal states.
	{ID: "search-type", HintKey: "type", Short: "to search"},
	{ID: "search-backspace", HintKey: "⌫", Short: "delete"},
	{ID: "search-keep", HintKey: "⏎", Short: "keep"},
	{ID: "search-clear", HintKey: "esc", Short: "clear"},
	{ID: "jump-type", HintKey: "type", Short: "line number"},
	{ID: "jump-backspace", HintKey: "⌫", Short: "delete"},
	{ID: "jump-apply", HintKey: "⏎", Short: "jump"},
	{ID: "jump-cancel", HintKey: "esc", Short: "cancel"},
	{ID: "outdated-move", HintKey: "↑↓", Short: "move"},
	{ID: "outdated-attach", HintKey: "⏎", Short: "attach"},
	{ID: "outdated-skip", HintKey: "}", Short: "next"},
	{ID: "outdated-prev", HintKey: "{", Short: "prev"},
	{ID: "outdated-resolve", HintKey: "x", Short: "resolve"},
	{ID: "outdated-delete", HintKey: "d", Short: "delete"},
	{ID: "outdated-cancel", HintKey: "esc", Short: "cancel"},
	{ID: "confirm-delete", HintKey: "d", Short: "confirm"},
	{ID: "confirm-cancel", HintKey: "other", Short: "cancel"},

	// ---- help overlay ----
	{ID: "help-search", HelpSec: secHelp, ReadmeSec: rmHelp, Keys: "/", ReadmeKeys: "`/`", HintKey: "/", Short: "search", Long: "search the keymap: space-separated terms all match (AND), !term excludes; type to filter, Enter keeps, Esc clears", Usage: true},
	{ID: "help-scroll", HelpSec: secHelp, ReadmeSec: rmHelp, Keys: "↑↓ j k", ReadmeKeys: "`↑` `↓` / `k` `j` / `PgUp` `PgDn` / `g` `G`", HintKey: "↑↓", Short: "scroll", Long: "scroll the help (PgUp/PgDn half page, g/G first/last)", Usage: true},
	{ID: "help-close", HelpSec: secHelp, ReadmeSec: rmHelp, Keys: "esc q ?", ReadmeKeys: "`Esc` / `q` / `?`", HintKey: "esc", Short: "close", Long: "clear a kept search query first, then close help", Usage: true},
	{ID: "help-sections", HelpSec: secHelp, ReadmeSec: rmHelp, Keys: "tab shift+tab", ReadmeKeys: "`Tab` / `Shift+Tab`", HintKey: "tab", Short: "sections", Long: "jump to the next / previous help section"},

	// ---- comment editor ----
	{ID: "editor-note", HelpSec: secEditor, Keys: "", Long: "  inline below the edited line; replaces its comment card while open"},
	{ID: "editor-save", HelpSec: secEditor, ReadmeSec: rmEditor, Keys: "enter", ReadmeKeys: "`Enter`", HintKey: "⏎", Short: "save", Long: "save (empty text deletes the comment; in a reply editor an empty reply is not added)", Usage: true},
	{ID: "editor-newline", HelpSec: secEditor, ReadmeSec: rmEditor, Keys: "shift+enter", ReadmeKeys: "`Shift+Enter`", HintKey: "shift+⏎", Short: "newline", Long: "new line (Ctrl+J also inserts one where the terminal cannot report Shift+Enter)", Usage: true},
	{ID: "editor-save-alt", HelpSec: secEditor, ReadmeSec: rmEditor, Keys: "ctrl+s", ReadmeKeys: "`Ctrl+S`", Long: "save (same as Enter)", Usage: true},
	{ID: "editor-backspace", ReadmeSec: rmEditor, Keys: "backspace delete", ReadmeKeys: "`Backspace` / `Delete`", Long: "delete before / after the cursor (joins lines at boundaries)", Usage: false},
	{ID: "editor-move", HelpSec: secEditor, ReadmeSec: rmEditor, Keys: "← → ↑ ↓", ReadmeKeys: "`←` `→` `↑` `↓` / `Home` `End`", Long: "move by character / wrapped line; Home/End go to line start/end (ctrl+a / ctrl+e also work)", Usage: true},
	{ID: "editor-move-word", HelpSec: secEditor, ReadmeSec: rmEditor, Keys: "ctrl+← →", ReadmeKeys: "`Ctrl+←` `Ctrl+→` / `Alt+←` `Alt+→`", Long: "move by word", Usage: true},
	{ID: "editor-delete-word", HelpSec: secEditor, ReadmeSec: rmEditor, Keys: "ctrl+w", ReadmeKeys: "`Ctrl+W` / `Alt+Backspace`", Long: "delete the previous word (alt+backspace / alt+delete also work)", Usage: true},
	{ID: "editor-kill-line", HelpSec: secEditor, ReadmeSec: rmEditor, Keys: "ctrl+u k", ReadmeKeys: "`Ctrl+U` / `Ctrl+K`", Long: "delete to line start / end", Usage: true},
	{ID: "editor-yank", HelpSec: secEditor, ReadmeSec: rmEditor, Keys: "ctrl+y", ReadmeKeys: "`Ctrl+Y`", Long: "paste the last deleted text", Usage: true},
	{ID: "editor-undo", HelpSec: secEditor, ReadmeSec: rmEditor, Keys: "ctrl+z", ReadmeKeys: "`Ctrl+Z`", Long: "undo the last edit (consecutive typing is one step)", Usage: true},
	{ID: "editor-redo", HelpSec: secEditor, ReadmeSec: rmEditor, Keys: "ctrl+shift+z", ReadmeKeys: "`Ctrl+Shift+Z`", Long: "redo the undone edit (needs a terminal that reports Ctrl+Shift+Z separately)", Usage: true},
	{ID: "editor-external", HelpSec: secEditor, ReadmeSec: rmEditor, Keys: "ctrl+o", ReadmeKeys: "`Ctrl+O`", Long: "open the comment in $VISUAL/$EDITOR and load the edited text back (undoable)", Usage: true},
	{ID: "editor-cancel", HelpSec: secEditor, ReadmeSec: rmEditor, Keys: "esc", ReadmeKeys: "`Esc`", HintKey: "esc", Short: "cancel", Long: "cancel without saving (press twice when the text was modified)", Usage: true},
	{ID: "editor-quit", ReadmeSec: rmEditor, Keys: "ctrl+c", ReadmeKeys: "`Ctrl+C`", Long: "quit diffwalk (press twice when the text was modified)", Usage: false},

	// ---- claude sessions ----
	{ID: "comments-move", HelpSec: secComments, ReadmeSec: rmComments, Keys: "↑↓ j k", ReadmeKeys: "`↑` `↓` / `k` `j` / `g` `G`", HintKey: "↑↓", Short: "move", Long: "move between comment rows", Usage: true, Ctx: ctxComments, Bindings: []keyBinding{bindKey(model.commentsMove, "up", "k", "down", "j", "home", "g", "end", "G")}},
	{ID: "comments-half-down", HelpSec: secComments, ReadmeSec: rmComments, Keys: "ctrl+d pgdown", ReadmeKeys: "`Ctrl+D` / `PgDn`", Long: "half page down", Usage: true, Ctx: ctxComments, Bindings: []keyBinding{bindKey(model.commentsHalfPage, "ctrl+d", "pgdown")}},
	{ID: "comments-half-up", HelpSec: secComments, ReadmeSec: rmComments, Keys: "ctrl+u pgup", ReadmeKeys: "`Ctrl+U` / `PgUp`", Long: "half page up", Usage: true, Ctx: ctxComments, Bindings: []keyBinding{bindKey(model.commentsHalfPage, "ctrl+u", "pgup")}},
	{ID: "comments-open", HelpSec: secComments, ReadmeSec: rmComments, Keys: "⏎ l →", ReadmeKeys: "`Enter` / `l` / `→`", HintKey: "⏎", Short: "open", Long: "jump to the comment's diff line", Usage: true, Ctx: ctxComments, Bindings: []keyBinding{bindKey(model.commentsOpenSelected, "enter", "l", "right")}},
	{ID: "comments-filter", HelpSec: secComments, ReadmeSec: rmComments, Keys: "/", ReadmeKeys: "`/`", HintKey: "/", Short: "filter", Long: "filter comments by path, text (root or replies) or author (any message): space-separated terms all match (AND, each term may hit any field), !term excludes; type to filter, Enter keeps, Esc clears", Usage: true, Ctx: ctxComments, Bindings: []keyBinding{bindKey(model.commentsStartFilter, "/")}},
	{ID: "comments-sort", HelpSec: secComments, ReadmeSec: rmComments, Keys: "o O", ReadmeKeys: "`o` / `O`", HintKey: "o", Short: "sort", Long: "cycle comment sort: path / status / updated / unresolved / open / outdated / replies / author (O cycles backwards)", Usage: true, Ctx: ctxComments, Bindings: []keyBinding{bindKey(model.commentsSortKey, "o", "O")}},
	{ID: "comments-state-filter", HelpSec: secComments, ReadmeSec: rmComments, Keys: "s S", ReadmeKeys: "`s` / `S`", HintKey: "s", Short: "state", Long: "cycle comment state filter: all / open / resolved / outdated / unresolved (S cycles backwards)", Usage: true, Ctx: ctxComments, Bindings: []keyBinding{bindKey(model.commentsStateFilterKey, "s", "S")}},
	{ID: "comments-unresolved-filter", HelpSec: secComments, ReadmeSec: rmComments, Keys: "f", ReadmeKeys: "`f`", Long: "show only unresolved comments (open + outdated) from all; clears any other state filter back to all", Usage: true, Ctx: ctxComments, Bindings: []keyBinding{bindKey(model.commentsStateFilterKey, "f")}},
	{ID: "comments-edit", HelpSec: secComments, ReadmeSec: rmComments, Keys: "e", ReadmeKeys: "`e`", HintKey: "e", Short: "edit", Long: "edit the selected comment's root message (inline editor)", Usage: true, Ctx: ctxComments, Bindings: []keyBinding{bindKey(model.commentsEdit, "e")}},
	{ID: "comments-reply", HelpSec: secComments, ReadmeSec: rmComments, Keys: "a", ReadmeKeys: "`a`", HintKey: "a", Short: "reply", Long: "reply to the selected comment thread (inline reply editor)", Usage: true, Ctx: ctxComments, Bindings: []keyBinding{bindKey(model.commentsReply, "a")}},
	{ID: "comments-resolve", HelpSec: secComments, ReadmeSec: rmComments, Keys: "x", ReadmeKeys: "`x`", HintKey: "x", Short: "resolve", Long: "mark the selected comment resolved / reopened (with a text or state filter active: every visible comment)", Usage: true, Ctx: ctxComments, Bindings: []keyBinding{bindKey(model.commentsResolve, "x")}},
	{ID: "comments-delete", HelpSec: secComments, ReadmeSec: rmComments, Keys: "d", ReadmeKeys: "`d`", HintKey: "d", Short: "delete", Long: "delete the selected comment (press twice to confirm; with a text or state filter active: every visible comment)", Usage: true, Ctx: ctxComments, Bindings: []keyBinding{bindKey(model.commentsDelete, "d")}},
	{ID: "comments-delete-all", HelpSec: secComments, ReadmeSec: rmComments, Keys: "X", ReadmeKeys: "`X`", Long: "delete every visible comment in one confirmation (press d to confirm)", Usage: true, Ctx: ctxComments, Bindings: []keyBinding{bindKey(model.commentsDeleteAll, "X")}},
	{ID: "comments-export", HelpSec: secComments, ReadmeSec: rmComments, Keys: "y", ReadmeKeys: "`y`", Long: "export open comments to clipboard and .git/diffwalk/comments.md (with a text or state filter: the visible rows)", Usage: true, Ctx: ctxComments, Bindings: []keyBinding{bindKey(model.commentsExport, "y")}},
	{ID: "comments-send", HelpSec: secComments, ReadmeSec: rmComments, Keys: "Y", ReadmeKeys: "`Y`", Long: "send open comments to a running Claude Code session (with a text or state filter: the visible rows)", Usage: true, Ctx: ctxComments, Bindings: []keyBinding{bindKey(model.commentsSend, "Y")}},
	{ID: "comments-reload", HelpSec: secComments, ReadmeSec: rmComments, Keys: "r", ReadmeKeys: "`r`", HintKey: "r", Short: "reload", Long: "reload the change list and re-read comments and outdated state, keeping the filter, sort and selected comment", Usage: true, Ctx: ctxComments, Bindings: []keyBinding{bindKey(model.commentsReload, "r")}},
	{ID: "comments-cancel", HelpSec: secComments, ReadmeSec: rmComments, Keys: "esc q", ReadmeKeys: "`Esc` / `q`", HintKey: "esc", Short: "back", Long: "clear a kept filter first, otherwise back to the tree", Usage: true},
	{ID: "comments-help", Keys: "?", ReadmeKeys: "`?`", HintKey: "?", Short: "help", Long: "show the keymap", Usage: false},
	{ID: "claude-move", HelpSec: secClaude, ReadmeSec: rmClaude, Keys: "↑↓ j k", ReadmeKeys: "`↑` `↓` / `k` `j` / `g` `G`", HintKey: "↑↓", Short: "move", Long: "move between running sessions", Usage: true, Ctx: ctxClaude, Bindings: []keyBinding{bindKey(model.claudeMove, "up", "k", "down", "j", "home", "g", "end", "G")}},
	{ID: "claude-half-down", HelpSec: secClaude, ReadmeSec: rmClaude, Keys: "ctrl+d pgdown", ReadmeKeys: "`Ctrl+D` / `PgDn`", Long: "half page down", Usage: true, Ctx: ctxClaude, Bindings: []keyBinding{bindKey(model.claudeHalfPage, "ctrl+d", "pgdown")}},
	{ID: "claude-half-up", HelpSec: secClaude, ReadmeSec: rmClaude, Keys: "ctrl+u pgup", ReadmeKeys: "`Ctrl+U` / `PgUp`", Long: "half page up", Usage: true, Ctx: ctxClaude, Bindings: []keyBinding{bindKey(model.claudeHalfPage, "ctrl+u", "pgup")}},
	{ID: "claude-send", HelpSec: secClaude, ReadmeSec: rmClaude, Keys: "⏎ l →", ReadmeKeys: "`Enter` / `l` / `→`", HintKey: "⏎", Short: "send", Long: "send comments to the selected running session", Usage: true, Ctx: ctxClaude, Bindings: []keyBinding{bindKey(model.claudeSend, "enter", "l", "right")}},
	{ID: "claude-filter", HelpSec: secClaude, ReadmeSec: rmClaude, Keys: "/", ReadmeKeys: "`/`", HintKey: "/", Short: "filter", Long: "filter sessions by name, path or session id: space-separated terms all match (AND), !term excludes; type to filter, Enter keeps, Esc clears", Usage: true, Ctx: ctxClaude, Bindings: []keyBinding{bindKey(model.claudeStartFilter, "/")}},
	{ID: "claude-rescan", HelpSec: secClaude, ReadmeSec: rmClaude, Keys: "r", ReadmeKeys: "`r`", HintKey: "r", Short: "rescan", Long: "rescan running sessions", Usage: true, Ctx: ctxClaude, Bindings: []keyBinding{bindKey(model.claudeRescan, "r")}},
	{ID: "claude-cancel", HelpSec: secClaude, ReadmeSec: rmClaude, Keys: "esc q", ReadmeKeys: "`Esc` / `q`", HintKey: "esc", Short: "cancel", Long: "back to the previous page without sending (clears a kept filter first)", Usage: true},
	{ID: "claude-help", Keys: "?", ReadmeKeys: "`?`", HintKey: "?", Short: "help", Long: "show the keymap", Usage: false},

	// ---- mouse ----
	{ID: "mouse-click", HelpSec: secMouse, ReadmeSec: rmMouse, Keys: "click", ReadmeKeys: "Click", Long: "select a row; double-click it to open the diff or fold the directory; in the ref picker, click a branch to load its commits", Usage: true},
	{ID: "mouse-dblclick", HelpSec: secMouse, ReadmeSec: rmMouse, Keys: "double-click", ReadmeKeys: "Double-click", Long: "open an uncommented line's editor, toggle a commented line or card fold, send to a session, or pick a branch's default ref (its latest commit, or the working tree when editing the head on the checked-out branch) or a commit", Usage: true},
	{ID: "mouse-hover", HelpSec: secMouse, ReadmeSec: rmMouse, Keys: "hover", ReadmeKeys: "Hover", Long: "highlight rows, picker columns and header chips (lighter than the selected row)", Usage: true},
	{ID: "mouse-wheel", HelpSec: secMouse, ReadmeSec: rmMouse, Keys: "wheel", ReadmeKeys: "Wheel", Long: "scroll the viewport on any list page without moving the cursor; in the ref picker it scrolls the column under the pointer", Usage: true},
	{ID: "mouse-header", HelpSec: secMouse, ReadmeSec: rmMouse, Keys: "header", ReadmeKeys: "Header", Long: "click a ref chip to pick that ref; click a quick button to edit it, double-click to apply", Usage: true},
	{ID: "mouse-drag", HelpSec: secMouse, ReadmeSec: rmMouse, Keys: "shift+drag", ReadmeKeys: "Shift+drag", Long: "select text with the terminal; while the comment editor is open mouse reporting is off, so just drag to select and copy", Usage: true},
}

// keymapByID indexes keymap for footer hint lookups.
var keymapByID = func() map[string]*keyEntry {
	m := make(map[string]*keyEntry, len(keymap))
	for i := range keymap {
		m[keymap[i].ID] = &keymap[i]
	}
	return m
}()

// keyDispatch indexes the page key bindings by context and canonical key
// string. It is built from keymap once so the copy table and the page key
// handlers cannot drift.
var keyDispatch = func() map[keyContext]map[string]func(model, string) (tea.Model, tea.Cmd) {
	out := map[keyContext]map[string]func(model, string) (tea.Model, tea.Cmd){}
	for i := range keymap {
		e := &keymap[i]
		if e.Ctx == ctxNone {
			continue
		}
		if out[e.Ctx] == nil {
			out[e.Ctx] = map[string]func(model, string) (tea.Model, tea.Cmd){}
		}
		for _, b := range e.Bindings {
			for _, k := range b.Keys {
				if _, dup := out[e.Ctx][k]; !dup {
					out[e.Ctx][k] = b.Run
				}
			}
		}
	}
	return out
}()

// dispatchContext resolves canonical key k in the page dispatch context and
// runs its bound handler. It reports handled=false when no binding matches.
func (m model) dispatchContext(ctx keyContext, k string) (tea.Model, tea.Cmd, bool) {
	handlers := keyDispatch[ctx]
	if handlers == nil {
		return m, nil, false
	}
	run := handlers[k]
	if run == nil {
		return m, nil, false
	}
	nm, cmd := run(m, k)
	return nm, cmd, true
}

// hintKey returns the footer keycap text for id, panicking on an unknown ID so
// a stale hint reference fails loudly in tests.
func hintKey(id string) string {
	e, ok := keymapByID[id]
	if !ok {
		panic("unknown keymap id: " + id)
	}
	if e.HintKey != "" {
		return e.HintKey
	}
	return e.Keys
}

// hintDesc returns the footer description for id.
func hintDesc(id string) string {
	e, ok := keymapByID[id]
	if !ok {
		panic("unknown keymap id: " + id)
	}
	return e.Short
}

// hintFor renders the footer keycap hint for a keymap id.
func (m model) hintFor(id string) string {
	return m.keyHint(hintKey(id), hintDesc(id))
}

// hintDescFor renders a footer hint for id with a state-dependent description
// (e.g. "show hidden" / "hide hidden") instead of the table's Short text.
func (m model) hintDescFor(id, desc string) string {
	return m.keyHint(hintKey(id), desc)
}

// helpKeyCol is the minimum key-column width of the help page: both the keymap
// sections and the repo status legend pad keys to the widest key in the table
// (at least this width) so every description starts at the same column.
const helpKeyCol = 15

// helpKeyWidthCached is the help key-column width for the static keymap table,
// computed once at package init so per-row help rendering never rescans it.
var helpKeyWidthCached = computeHelpKeyWidth()

// computeHelpKeyWidth measures the widest key string in the keymap table plus
// one separator space, never below helpKeyCol.
func computeHelpKeyWidth() int {
	w := helpKeyCol
	for _, e := range keymap {
		if e.HelpSec == "" || e.Keys == "" {
			continue
		}
		if kw := vw(e.Keys) + 1; kw > w {
			w = kw
		}
	}
	return w
}

// helpKeyWidth returns the cached help key-column width: the widest key string
// in the keymap table plus one separator space, never below helpKeyCol, so no
// key row overflows into its description and every description starts at the
// same column.
func helpKeyWidth() int {
	return helpKeyWidthCached
}

// wrapHeading hard-wraps a long plain line to width columns (word boundaries),
// keeping every word so the sections index never drops a section name.
func wrapHeading(s string, width int) string {
	words := strings.Fields(s)
	if len(words) == 0 {
		return ""
	}
	var b strings.Builder
	line := words[0]
	for _, w := range words[1:] {
		if vw(line)+1+vw(w) > width {
			b.WriteString(line)
			b.WriteString("\n")
			line = w
			continue
		}
		line += " " + w
	}
	b.WriteString(line)
	b.WriteString("\n")
	return b.String()
}

// helpSections is the order the help page lists the keymap sections in.
var helpSections = []string{secNav, secTree, secRepo, secPicker, secDiff, secEditor, secComments, secClaude, secHelp, secMouse}

// helpRow renders one help-page row with the key in a fixed-width column.
// The key column is bold accent, the description body text; with a non-empty
// query the matching substrings of the description are highlighted in bold
// accent. The row is written into one pre-sized builder.
func (m model) helpRow(k, d string) string { return m.helpRowStyled(k, d, m.theme.Body, "") }

// helpRowStyled renders one help-page row with the key in a fixed-width bold
// column and the description in descColor, highlighting query matches.
func (m model) helpRowStyled(k, d, descColor, query string) string {
	keyW := helpKeyWidth()
	pad := keyW - vw(k)
	var b lineBuilder
	b.prealloc(3 + len(k) + max(0, pad) + len(d) + 16)
	b.add("   ")
	b.sb.WriteString(sgrBold)
	b.addColoredPadded(m.theme.Accent, k, pad)
	b.sb.WriteString(sgrUnbold)
	if query != "" {
		b.writeMatchText(descColor, false, m.theme.Accent, d, queryMatchSpans(d, query))
	} else {
		b.addColored(descColor, d)
	}
	return b.String()
}

// helpDescWidth is the number of columns available to a help description on
// the help page at the current terminal width: the terminal width minus the
// left indent and the fixed key column. It is at least 1 so narrow terminals
// still render one column of text instead of dropping it.
func (m model) helpDescWidth() int {
	w := m.width - (3 + helpKeyWidth())
	if w < 1 {
		return 1
	}
	return w
}

// helpEntryRows renders one keymap entry for the help page, wrapping the
// description and each note to the description column when the terminal is
// too narrow for a single line. Continuation rows use the same description
// column so wrapped text stays aligned with the key column. Notes (indented
// remark lines) render in the dim colour.
func (m model) helpEntryRows(k, d string, notes []string) []string {
	return m.helpEntryRowsQuery(k, d, notes, "")
}

// helpEntryRowsQuery is helpEntryRows with the query's include terms
// highlighted in the description and notes.
func (m model) helpEntryRowsQuery(k, d string, notes []string, query string) []string {
	w := m.helpDescWidth()
	var rows []string
	rows = append(rows, m.helpWrappedRowsStyled(k, d, w, m.theme.Body, query)...)
	for _, note := range notes {
		rows = append(rows, m.helpWrappedRowsStyled("", note, w, m.theme.Dim, query)...)
	}
	return rows
}

// helpWrappedRows wraps one help text to w columns with body-coloured
// descriptions. Text with its own leading indent keeps that indent on every
// continuation row; wrapping is done against the remaining width so the
// prefixed row never exceeds w.
func (m model) helpWrappedRows(k, text string, w int) []string {
	return m.helpWrappedRowsStyled(k, text, w, m.theme.Body, "")
}

// helpWrappedRowsStyled is helpWrappedRows with a description colour and an
// optional query highlight.
func (m model) helpWrappedRowsStyled(k, text string, w int, descColor, query string) []string {
	lead := len(text) - len(strings.TrimLeft(text, " "))
	prefix := spaceString(lead)
	lines := wrapTextLines(strings.TrimLeft(text, " "), max(1, w-lead))
	rows := make([]string, 0, len(lines))
	for i, ln := range lines {
		key := ""
		if i == 0 {
			key = k
		}
		// The query highlight works on the visible text; the leading indent
		// prefix is plain spaces and never contains a match.
		rows = append(rows, m.helpRowStyled(key, prefix+ln, descColor, query))
	}
	return rows
}

// helpSectionHeader renders one help section heading as a compact bold
// accent label (" ▸ name"), modelled on k9s/lazygit help overlays: no
// full-width rule, so sections read as short, scannable landmarks.
func (m model) helpSectionHeader(sec string) string {
	out := " " + sgrBold + fg(m.theme.Accent, "▸ "+sec) + sgrUnbold
	return trimWidth(out, m.width)
}

// helpMatchTerms reports whether every lowercased term occurs in at least one
// of fields (AND across terms, any field per term); "!word" exclusion terms
// must occur in no field (matchQueryTermsFields).
func helpMatchTerms(terms []string, fields ...string) bool {
	if len(terms) == 0 {
		return true
	}
	lower := make([]string, len(fields))
	for i, f := range fields {
		lower[i] = strings.ToLower(f)
	}
	return matchQueryTermsFields(terms, lower...)
}

// helpMatch reports whether every query term occurs in any field,
// case-insensitively.
func helpMatch(query string, fields ...string) bool {
	return helpMatchTerms(queryTerms(query), fields...)
}

// keyEntrySearchLower holds a keymap entry's lowercased searchable fields
// (Keys, Long, Short and Notes), precomputed once for the static keymap table
// so help search filtering never lowercases every field per query.
type keyEntrySearchLower struct {
	fields []string
}

func lowerKeyEntryFields(e keyEntry) keyEntrySearchLower {
	fields := make([]string, 0, 3+len(e.Notes))
	fields = append(fields, strings.ToLower(e.Keys), strings.ToLower(e.Long), strings.ToLower(e.Short))
	for _, n := range e.Notes {
		fields = append(fields, strings.ToLower(n))
	}
	return keyEntrySearchLower{fields: fields}
}

// keymapSearchLower is keymap's precomputed lowercase search fields, aligned
// with keymap by index.
var keymapSearchLower = func() []keyEntrySearchLower {
	out := make([]keyEntrySearchLower, len(keymap))
	for i, e := range keymap {
		out[i] = lowerKeyEntryFields(e)
	}
	return out
}()

// helpEntryMatchesLowered reports whether the precomputed lowercase fields
// match an already-lowercased query.
func helpEntryMatchesLowered(i int, lowerQuery string) bool {
	return helpEntryMatchesLoweredTerms(i, queryTerms(lowerQuery))
}

// helpEntryMatchesLoweredTerms reports whether every term occurs in at least
// one of the entry's precomputed lowercase fields.
func helpEntryMatchesLoweredTerms(i int, terms []string) bool {
	if i < 0 || i >= len(keymapSearchLower) {
		return false
	}
	if len(terms) == 0 {
		return true
	}
	return matchQueryTermsFields(terms, keymapSearchLower[i].fields...)
}

// helpEntryMatches reports whether a keymap entry matches the help search:
// its key names, description, footer short text or notes.
func helpEntryMatches(e keyEntry, query string) bool {
	return helpMatchTerms(queryTerms(query), lowerKeyEntryFields(e).fields...)
}

// keymapSectionIdx indexes keymap entry indices by HelpSec in table order,
// built once at package init so help filtering walks only one section's
// entries instead of rescanning the whole table for every section.
var keymapSectionIdx = func() map[string][]int {
	out := map[string][]int{}
	for i, e := range keymap {
		if e.HelpSec == "" {
			continue
		}
		out[e.HelpSec] = append(out[e.HelpSec], i)
	}
	return out
}()

// helpKeymapLinesFor renders the help-page keymap rows from the keymap table,
// keeping only entries matching query (all entries when query is empty). A
// section header is shown only when the section has a matching entry.
func (m model) helpKeymapLinesFor(query string) []string {
	q := strings.TrimSpace(query)
	terms := queryTerms(q)
	var out []string
	for _, sec := range helpSections {
		var rows []string
		for _, i := range keymapSectionIdx[sec] {
			e := keymap[i]
			if len(terms) > 0 && !helpEntryMatchesLoweredTerms(i, terms) {
				continue
			}
			rows = append(rows, m.helpEntryRowsQuery(e.Keys, e.Long, e.Notes, q)...)
		}
		if len(rows) == 0 {
			continue
		}
		if len(out) > 0 {
			out = append(out, "")
		}
		out = append(out, m.helpSectionHeader(sec))
		out = append(out, rows...)
	}
	return out
}

// helpKeymapLines renders the unfiltered help-page keymap rows.
func (m model) helpKeymapLines() []string { return m.helpKeymapLinesFor("") }

// KeymapUsageText renders the keys block for diffwalk --help at the default
// width (100 columns).
func KeymapUsageText() string { return KeymapUsageTextAt(100) }

// KeymapUsageDescCol returns the display column where KeymapUsageTextAt starts
// each key description (four-space indent plus the key column), so callers
// can style the key column of that plain text.
func KeymapUsageDescCol() int { return 4 + helpKeyWidth() }

// KeymapUsageTextAt renders the keys block for diffwalk --help wrapped to
// width columns: each entry's description word-wraps with continuation rows
// aligned to the description column, keeping the full text. The key column
// uses the same width as the interactive help page.
func KeymapUsageTextAt(width int) string {
	if width < 40 {
		width = 40
	}
	keyW := helpKeyWidth()
	descCol := 4 + keyW
	wrapW := width - descCol
	if wrapW < 8 {
		wrapW = 8
	}
	var b strings.Builder
	b.WriteString("diffwalk keys — full TUI key reference\n\n")
	b.WriteString(wrapHeading("sections: "+strings.Join(helpSections, " · "), width))
	b.WriteString("\nKEYS\n")
	first := true
	for _, sec := range helpSections {
		entries := make([]keyEntry, 0, len(keymapSectionIdx[sec]))
		for _, i := range keymapSectionIdx[sec] {
			e := keymap[i]
			if e.Usage && e.Keys != "" {
				entries = append(entries, e)
			}
		}
		if len(entries) == 0 {
			continue
		}
		if !first {
			b.WriteString("\n")
		}
		first = false
		b.WriteString("  " + sec + ":\n")
		for _, e := range entries {
			lines := wrapTextLines(e.Long, wrapW)
			if len(lines) == 0 {
				lines = []string{""}
			}
			for i, ln := range lines {
				if i == 0 {
					b.WriteString("    " + fill(e.Keys, keyW-1) + " " + ln + "\n")
				} else {
					b.WriteString(strings.Repeat(" ", descCol))
					b.WriteString(ln)
					b.WriteString("\n")
				}
			}
			for _, note := range e.Notes {
				lead := len(note) - len(strings.TrimLeft(note, " "))
				noteLines := wrapTextLines(strings.TrimLeft(note, " "), max(1, wrapW-lead))
				if len(noteLines) == 0 {
					noteLines = []string{""}
				}
				for _, ln := range noteLines {
					b.WriteString(strings.Repeat(" ", descCol+lead))
					b.WriteString(ln)
					b.WriteString("\n")
				}
			}
		}
	}
	return b.String()
}

// readmeKeymapMarkdown renders the README ## Keys section body from the same
// table. Section headings and the picker note stay here so README structure
// is fixed while the rows stay in sync with the table.
func readmeKeymapMarkdown() string {
	var b strings.Builder
	heading := func(t string) {
		b.WriteString(t + "\n\n")
	}
	table := func(sec string) {
		b.WriteString("| Key | Action |\n|---|---|\n")
		for _, e := range keymap {
			if e.ReadmeSec != sec || e.Keys == "" {
				continue
			}
			key := e.ReadmeKeys
			if key == "" {
				key = "`" + e.Keys + "`"
			}
			b.WriteString("| " + key + " | " + e.Long + " |\n")
		}
		b.WriteString("\n")
	}
	heading("**Navigation (every page)**")
	table(rmNav)
	heading("**Repository picker (outside a git repository)**")
	table(rmRepo)
	heading("**Tree**")
	table(rmTree)
	heading("**Diff**")
	table(rmDiff)
	heading("**Comment editor** (open from the diff page with `i` or double-click; `a` opens the reply editor)")
	table(rmEditor)
	heading("**Comments overview** (open from the tree page with `C`)")
	table(rmComments)
	heading("**Claude session picker** (open from the diff or tree page with `Y`)")
	table(rmClaude)
	heading("**Help overlay** (open with `?`)")
	table(rmHelp)
	heading("**Ref picker**")
	b.WriteString("The picker opens with the **commit column** focused (the child list you act\non); the branch column stays visible and one click or `Tab` away.\n\n")
	table(rmPicker)
	heading("**Mouse**")
	for _, e := range keymap {
		if e.ReadmeSec != rmMouse {
			continue
		}
		b.WriteString("- **" + e.ReadmeKeys + "** — " + e.Long + ".\n")
	}
	return strings.TrimRight(b.String(), "\n")
}
