# diffwalk

Review every change in a repository the way an IDE's diff panel does: a file tree
on the left shows the shape and the size of the change set, and one file at a
time opens as a full-page diff on the right. Written for reviewing what an agent
changed, where the change set is large and the reviewer gets interrupted.

It runs in the terminal, works over SSH, and diffs against any two refs — not
just the last commit.

## What it does that `git diff` does not

`git diff` prints everything at once. That is fine for three files and unusable
for three hundred: there is no sense of scope, no record of what you have
already read, and low-attention files drown out the real changes.

diffwalk adds three things:

1. **A tree.** Changes grouped by directory, with per-directory counters, so the
   scope of the change set is visible before you read a single line.
2. **Review state.** A file is marked as soon as you open it, and `Space` marks
   or unmarks it directly. The tree dims what is done and shows `2/5` on
   directories in progress. Marks persist in a global SQLite database
   (`~/.diffwalk/diffwalk.db`): if you step away mid-review, the tree still
   shows where you stopped.
3. **Low-attention file filtering.** Lock files, generated code and `*_test.go`
   are hidden by default, can be shown with one key, and follow a configurable
   `.gitignore`-style rule file (built-in defaults; generate and edit).

## Install

Requires Go 1.27 or newer — the `go` line in `go.mod`. That is the toolchain
the project is built and tested with; no older release has been tried.

```bash
go install github.com/lonsty/diffwalk/cmd/diffwalk@latest
```

Or from a clone:

```bash
git clone https://github.com/lonsty/diffwalk
cd diffwalk
go build -o "$(go env GOPATH)/bin/diffwalk" ./cmd/diffwalk
```

Runtime requirements:

| Dependency | Why | Without it |
|---|---|---|
| `git` | every read comes from git | does not run |
| [`delta`](https://github.com/dandavison/delta) | colours and side-by-side layout | raw unified diff is shown |
| a Nerd Font | file-type icons | set `DIFFWALK_ICONS=0` |

### Configuration

Settings can be stored in a global config file and overridden by environment
variables (command-line flags win over both). The file is
`$XDG_CONFIG_HOME/diffwalk/config` (or `~/.config/diffwalk/config`): one
`key = value` per line, `#` comments, keys `base`, `compare`, `layout`,
`theme`, `icons` (`0`/`1`/`true`/`false`) and `whitespace` (`ignore`/`1`/
`true`/`false`/`0`). A missing file means defaults; an unreadable or
malformed file is reported on the tree page status bar as `config: <err>`
(CLIs exit 1) and its settings are not applied. `diffwalk config init` writes
a commented template (never overwrites), `diffwalk config show` prints each
setting's effective value and source (`env`/`config`/`default`), and
`diffwalk config path` prints the file path.

Environment variables override the config file when non-empty:

| Variable | Values | Default | Meaning |
|---|---|---|---|
| `DIFFWALK_HOME` | any directory path | `~/.diffwalk` | data directory for `diffwalk.db` (review marks, bookmarks and comments) and `history.json` (per-input query history, up to 50 entries per input; a corrupt file starts empty with a `history:` notice) |
| `DIFFWALK_BASE` | any ref | auto-detected | initial base ref (also `base` in the config file) |
| `DIFFWALK_COMPARE` | `two-dot`, `three-dot` | `two-dot` | comparison mode (also `compare`) |
| `DIFFWALK_LAYOUT` | `auto`, `unified`, `split` | `auto` | diff layout; `auto` uses side-by-side at 150+ columns (also `layout`) |
| `DIFFWALK_WHITESPACE` | `ignore`, `1`, `true` | unset | start on the diff page ignoring whitespace-only changes (`git diff -w`; the tree page's `W` toggles the same view); also the default for the read-only CLIs `stats`, `comment review` and the plain `mark list` (`--ignore-whitespace` / `--no-ignore-whitespace` override it; `mark list --stale`/`--scope` and the mark write commands always use the full change set); also `whitespace` in the config file |
| `DIFFWALK_THEME` | `auto`, `dark`, `light` | `auto` | colour theme; `auto` follows the terminal background (also `theme`) |
| `DIFFWALK_ICONS` | `0`, `1` | `1` | `0` turns off Nerd Font icons (also `icons`) |
| `NO_COLOR` | any non-empty value | unset | disables colour output in the UI and diff; takes precedence over `DIFFWALK_THEME` |

Low-attention files are configured in a separate file, not an environment
variable: `$XDG_CONFIG_HOME/diffwalk/ignore` (or `~/.config/diffwalk/ignore`).

## Usage

```bash
diffwalk                  # auto-pick the base ref, head is the working tree
diffwalk origin/master    # explicit base ref
diffwalk HEAD~5           # a commit works too
diffwalk --compare three-dot main feature/x   # compare from the merge-base to head
diffwalk --help           # sections: usage, commands, options, environment, files, examples
diffwalk help keys        # full TUI key reference (same source as "?" in the TUI)
diffwalk help comment     # same as diffwalk comment --help
diffwalk --debug-diff     # non-interactive diagnostics: refs, files, scope, comments
diffwalk --debug-diff --json   # the same diagnostics as one JSON object
diffwalk --version
```

Run it from anywhere inside the repository. Every git call is made at the
repository root and paths are root-relative, so starting in a subdirectory
shows the same list as starting at the top.

Running diffwalk **outside** a git repository opens the repository picker
instead of failing: it scans the current directory up to two group levels
deep (`group/subgroup/repo`), shows the repositories as a tree with their
branch and a prompt-style status summary, and enters the usual single-repo
view when you pick one. `Esc` / `q` inside a repository steps back one level (diff -> tree (or the
comments overview when the diff was opened from it) -> repository list), so a multi-repo review no longer needs a `cd` and a
relaunch per project.

Discovery rules:

- Repositories are looked for at most two group levels down from the starting
  directory: `./repo`, `./group/repo` and `./group/subgroup/repo` are found;
  anything deeper is not scanned.
- Once a directory contains `.git` (a directory or a worktree `.git` file) it
  is listed and not descended into, so nested repositories are not listed
  separately.
- Hidden directories (leading `.`) and `node_modules`, `vendor`, `target`,
  `dist`, `build` are skipped. Unreadable directories are ignored rather than
  aborting the scan.
- Discovery walks the directory tree with `os.ReadDir`; each repository's
  status is read from `git status --porcelain=v2 --branch -z`, so no
  human-readable output is parsed and no repository is modified.

### Choosing what to compare

The base and head are shown as two chips in the top right of every
single-repository screen: `b ‹origin/master› ... h ‹feature/x› 󰉋`. What sits
inside `‹›` is the comment scope identity; what sits outside is only the
current view or working-tree state:

- `...` marks a **branch-pair MR** (two different branches). The chips read
  `b ‹origin/master› ... h ‹feature/x›`; when the head is the working tree the
  checked-out branch is shown with the folder-open glyph `󰉋` (`wt` when
  `DIFFWALK_ICONS=0`), or `‹detached›` on a detached HEAD. A side pinned to a
  historical commit keeps the branch identity inside `‹›` and puts the viewed
  commit outside it: `b ‹origin/master› @5b914ab⇣1 ... h ‹feature/x›`.
- `..` marks an exact **range**: same-branch comparisons (such as the `HEAD~n`
  quick pick), commit-to-working-tree comparisons, detached HEAD working trees
  and commit-only refs. Endpoints are written exactly inside `‹›`, e.g.
  `b ‹feature/x@F1⇣1› .. h ‹feature/x›`, `b ‹origin/master@M2› .. h ‹feature/x› 󰉋`
  or `b ‹M1› .. h ‹F2›`.

The separator is identity, not compare mode — `c` (or the title badge) switches
two-dot and three-dot, and the separator is decorative: it has no hover
highlight and no click action. The whole base span (keycap, chip, view suffix)
and head span (keycap, chip, view suffix, working-tree glyph) are clickable and
open the matching picker; `b` / `h` open the same pickers on the tree page, and
on the diff page they return to the tree after choosing. Hovering a chip shows
its role, value, state and the full scope key in the footer middle segment:
`role value · state · click to open picker · scope <full key>`, with states
`branch tip`, `working tree`, `pinned N behind tip`, `commit` or
`commit N behind tip`. On a narrow terminal the chips drop the outside view
suffix first, then shorten branch names, keeping the working-tree glyph.

The tree page's repository root row repeats the repository-picker status
summary next to the repository name: the current branch and the `+N` staged,
`!N` unstaged, `?N` untracked, `⇡N` ahead and `⇣N` behind counts. A clean
repository shows just the branch; a detached HEAD shows `@short`. Press `R` to
run a non-interactive `git fetch --all` and refresh the refs (fetch never runs
automatically).

The base defaults to, in order: `origin/main`, `origin/master`, `origin/HEAD`,
the current branch's upstream, then a local `main` or `master`. Repositories
with no remote fall through to the local branches, so a plain `git init` works.
The head defaults to the **working tree**, meaning uncommitted changes on
HEAD.

On the tree page the one-line header has three blocks: the page title on the
left, two quiet link-style **quick buttons** with superscript keys (`¹` the
default baseline such as `origin/master` to the working tree, `²` the latest
`n` commits `HEAD~n..HEAD` with `n` defaulting to 1), and the ref chips on the
right, separated by ` │ `. Press the digit or click a button (for `²` a single
click only opens the input). `²` opens a small input in the header showing the
current `n` selected as a block: the first digit overwrites it, later digits
append, Backspace deletes (an empty input shows a dimmed `1`), and Enter
applies (Esc cancels). Double-click `²` to apply the current `n` directly
without opening the input. Applying a range reloads the change list; other
pages (diff, ref picker, help) do not show or respond to quick buttons. Buttons
whose refs do not exist are omitted, duplicate ranges are dropped, and the
button matching the current range is shown bold white. As the terminal narrows
the quick buttons drop from right to left, then the whole block disappears, and
only then is the title clipped; the chips stay visible. Applying `²` gives a
same-branch range (`..`) whose endpoints are written inside `‹›`
(`b ‹work@hash⇣3› .. h ‹work›`); a `¹` branch-to-working-tree comparison uses
`...` when the base and checked-out branch differ, otherwise `..`. The
repository picker has no quick buttons; its header shows the scan summary
instead.

Two comparison modes are available, and `c` switches between them in the TUI
(the current mode is shown in the page title as `2-dot` or `3-dot`):

- **two-dot (default)** — compares the two ends directly, `git diff base
  head`. This matches what an IDE shows when comparing two branches: files
  with the same content on both sides cancel out, and `base`'s own changes
  appear on the `-` side.
- **three-dot** — computes the fork point with `git merge-base base head`
  and compares `merge-base..head`, so only the head branch's own changes
  since the fork are listed.

Pick the mode at startup with `--compare two-dot|three-dot` or the
`DIFFWALK_COMPARE` environment variable.

### Reviewing

The loop is: open a file, read it, go to the next one.

```
 tree › 7 files · 1 reviewed › [2-dot]                             ¹ master   ² last 1 │ b ‹master› ... h ‹feature/renewal› 󰉋
────────────────────────────────────────────────────────────────────────────────────────
 scheduler/
 ├─ cmd/                                                                         1
 │  └─ M main.go                                                    +8 -2  +++++-
 ├─ internal/                                                                  1/6
 │  ├─ logic/                                                                  1/4
 │  │  ├─ converter/                                                             1
 │  │  │  └─ D batch_renew.go                                                    D
 │  │  ├─ M batch_field_mapper.go                                   +8 -2  +++++-
 │  │  ├─ M keyword.go                                              +2 -1  +-
 │  │  └─ A renewal_scan.go                                           +13  ++++++++
 │  └─ repo/                                                                     2
 │     ├─ rpc/                                                                   1
 │     │  └─ M keyword.go                                           +5 -1  +++-
 │     └─ A db_renewal.go                                              +5  +++
────────────────────────────────────────────────────────────────────────────────────────
 ↑↓ move  ⏎ open  Space reviewed  a show hidden  c compare  b/h ref  ? help     7/13 · rows 1-13
```

- **Status letters**: `A` added (green), `M` modified (yellow), `D` deleted (red), `?` untracked (its own colour, distinct from `A` and the accent colour).
- **Directories** show `reviewed/total` on the right when a review is in
  progress, just the total before it starts, and dim out completely when done;
  the count uses neutral tones (dim → bold body → reviewed) and shares the file
  rows' text right edge, leaving the change-bar slot blank when it is shown.
  The project root line at the top is neutral bold body text, not the accent
  colour, because it is context rather than a clickable entry.
- **Files carry a right-hand status zone** plus a **change bar column** at
  the row's right edge: a fixed-width slot (left-aligned `++++----`, up to 16 cells
  on wide rows and about a fifth of the width on narrow ones, scaled against
  the largest change in the set; `+` added, `-` deleted) so bars start at the
  same column on every row and lengths are directly comparable. To its
  left is one right-aligned column of tokens joined by a dim ` · ` in a fixed
  order — reviewed `✓`; comment count as `<comment icon> N` (no active resolved),
  `<icon> resolved/total` while some are resolved, or dimmed `<icon> total/total`
  when all are (mirroring the directory `reviewed/total`; the icon is Nerd Font
  `nf-md-comment_text_outline`, or `◆` with `DIFFWALK_ICONS=0`), followed by a
  warning `!N` when the file has outdated comments (`N` = all outdated comments,
  resolved outdated ones included); `b N` when the file has N bookmarks of the
  current scope (accent colour, hidden when zero); `low` for low-attention files shown by `a`;
  then the diff stat. Rows stay compact with no marker column before the icons;
  on narrow terminals the name clips first, then the bar column drops, then
  tokens drop from the left while the diff stat stays visible.
- **Hidden low-attention files** do not appear at all; `a` includes them,
  dimmed.
- **Ignore-whitespace view**: `W` toggles the same state as the diff page's
  `w` and reloads the change list, so whitespace-only files drop out or come
  back. The title gains an `[ignore-ws]` badge and the footer shows
  `W whitespace`; when the whitespace-only files were all that changed the
  empty tree says `only whitespace-only changes (N hidden)` with `W show them`.
  Hidden whitespace-only files keep their reviewed marks and comments (their
  comment outdated state does not flip with the view).
- **Sort order**: `o` cycles the tree sibling order between `name` (default,
  directories first then names), `changes` (largest `+`/`-` totals first,
  ties by name), `status` (added, modified, deleted, renamed, untracked,
  ties by name), `low` (low-attention files first), `reviewed` (reviewed
  files first) and `unreviewed` (unreviewed files first), each with ties by
  name; `O` cycles backwards. Directories stay above files at every level and
  directory siblings stay in name order. The footer shows the current order
  (`sort: name` / `sort: changes` / `sort: status` / `sort: low` /
  `sort: reviewed` / `sort: unreviewed`); the cursor stays on the
  same node (matched by path) and the order combines with the path filter,
  review-state filter, hidden low-attention toggle and persists across
  reloads without being stored.
- **Review-state filter**: `u` cycles the tree between all files, unreviewed
  files only, reviewed files only, commented files only (files with any
  comment, open/resolved/outdated), outdated files only (files with at
  least one outdated comment) and bookmarked files only (files with at
  least one bookmark of the current scope; `U` cycles backwards). While a path filter
  is typed, the matched characters in directory and file names are shown in
  bold accent colour. The path filter and
  the low-attention toggle combine with it; the title and footer name the
  active filter, directory counts and `n`/`N` follow the filtered rows, and an
  empty filtered tree says how to clear it (`u show all files`). The filter is
  kept across reloads and never changes reviewed marks; in commented mode
  adding or deleting a comment refreshes the visible rows.

The tree header also summarizes the comments of the whole range with the
same three-type vocabulary as the diff footer (for example
`8 comments (4 open, 1 resolved, 3 outdated)`; omitted when the range has no
comments). The diff footer shows the comment counts of the **current file**
only.

`Space` toggles the reviewed mark on a file row and folds or unfolds a
directory row; the footer's `Space` hint follows the row under the cursor
(`Space reviewed` / `Space fold`). `V` toggles the whole change set in one
press: when any file is still unreviewed it marks every file reviewed,
otherwise it clears all marks (the status bar reports how many changed), and
directory counts, the active review filter and persistence follow. All list
pages (tree, ref picker, repository and Claude pickers) also page half a
screen at a time with `Ctrl+D`/`PgDn` and `Ctrl+U`/`PgUp`. Directory fold state is remembered by path
across tree rebuilds (typing or clearing a path filter, toggling low-attention
files, reloading the change list); expanding a directory clears the memory.
Opening a file marks it reviewed. The diff page is a full screen; `J` / `K`
move to the next and previous file without going back to the tree, and `n` /
`N` jump between search matches when a search is active. On the diff page `v`
toggles the current file's reviewed mark and `V` toggles every file in the
change set (the same action as the tree page's `V`); the tree counts, active
review filter and stored marks follow immediately. In the sample above
one file has been read, which is why `internal/` shows `1/6`.

A reviewed mark is tied to the file's base/head content fingerprint:
reloading the change list (`r`, `R` fetch, or switching refs/mode) and
refreshing/opening a file in the diff page recheck the fingerprint. If the
file's content changed since it was marked reviewed (for example an agent
edited it), the file turns unreviewed again — the diff page reports
`review invalidated` when that happens; unchanged files keep their mark, and
switching comparison range or mode does not carry marks across.

```
 diff › M internal/logic/batch_field_mapper.go › changed hunks › [2-dot]               b ‹master› ... h ‹feature/renewal›
────────────────────────────────────────────────────────────────────────
   1 ⋮  1 │package logic
   2 ⋮  2 │
   3 ⋮    │// mapBatchFields copies each key through unchanged.
     ⋮  3 │import "strings"
     ⋮  4 │
     ⋮  5 │// mapBatchFields converts the wire form into the domain form.
   4 ⋮  6 │func mapBatchFields(in map[string]string) map[string]string {
   5 ⋮    │        return in
     ⋮  7 │        out := make(map[string]string, len(in))
     ⋮  8 │        for k, v := range in {
     ⋮  9 │                out[k] = strings.TrimSpace(v)
     ⋮ 10 │        }
     ⋮ 11 │        return out
   6 ⋮ 12 │}
────────────────────────────────────────────────────────────────────────
 ↑↓ move  i comment  y export  Y send  ? help                         +8 -2   1/15
```

If loading the file's diff fails, the page shows `diff failed: <reason>`
with the file, mode and a `r retry · Esc back` hint (and the same error in the
status bar) instead of a blank pane; a reload whose file left the change set
closes the diff and returns to the tree with
`<path> is no longer in the change set`.

Press `C` on the diff page to copy the code line under the cursor to the
system clipboard (OSC 52, tmux passthrough inside tmux): the text is the
original diff line without line numbers, decoration or layout padding, and
the status bar reports `copied <path>:<line> (N chars)` (N counts
characters, not bytes); on a hunk header, decoration row, empty line or
empty diff the key writes nothing and reports `nothing to copy on this line`.
Press `H` to copy the raw unified diff of the hunk under the cursor (the `@@`
header through the lines before the next hunk, without delta decoration,
wrapping or file headers; the status bar reports
`copied <path> hunk @@<old>,<new> (N chars)`), and `D` to copy the whole file's
raw diff (`diff --git` onward; `copied diff <path> (N chars)`). On a hunk
header `H` copies that hunk; above the first hunk, on an empty diff or without
a raw diff the key writes nothing and reports `nothing to copy in this hunk`
(`D` reports `nothing to copy`).

Long diff lines scroll horizontally: `Shift+→` moves 8 columns right and
`Shift+←` moves 8 columns left (the footer shows `col N` while scrolled, and
card/editor rows stay unclipped); on a file with no overflowing line the key
reports `no long lines to scroll`.

Press `:` on the diff page to jump to a file line number: type the number
(new side first, then old side) and press `Enter`; `Esc` cancels and an
unknown line reports `line N is not in this diff`.

Diff search (`/`) normally scans the lines being shown. The query is split
on spaces into case-insensitive terms and a line matches only when every term
occurs on it (AND; the matched characters of each term are highlighted, with
adjacent or overlapping matches merged); a term written `!word` is an
exclusion and the line must not contain it (exclusions are not highlighted; a
bare `!` stays a plain term), and a blank query is no search at all. The same
`!word` exclusion works in every filter box (tree path filter, repo picker,
comments overview, Claude sessions and help search).
When the query has no match in the changed hunks (and the file has a hunk-rendered diff — not a
binary file, a pure rename, a `w` whitespace-only view or a failed load),
diffwalk also looks at the head-side whole file: the footer then reads
`/query  no match in diff · N lines in file` and the search input hint offers
`⏎ whole file`. Pressing `Enter` in that state keeps the query, switches to
the whole-file view and reloads the file, landing on the first whole-file
match (the status bar shows `no match in diff · showing whole file`); if the
read is still in flight, Enter remembers the fallback and switches as soon
as the read returns matches. That whole-file view is transient: opening
another file or closing the diff returns to the changed-hunks view (pressing
`f` manually makes the choice stick). If the whole file has no match either,
the footer stays at `/query  no match` and `Enter` only keeps the query as
before. The head-side lines are read once per file and cached (including
lowercased copies) until the file is reloaded, switched or the diff is
closed; clearing the query with `Esc` keeps the cache for the same file, and
a failed read is retried on the next query.

`f` switches between **changed hunks only** (three lines of context) and the
**whole file**, which shows how an edit sits in its surroundings. Press `s`
on the diff page to cycle the layout `auto → unified → split → auto`: `auto`
switches delta to a side-by-side layout from 151 terminal columns upward and
stays unified below that, `unified` and `split` force one layout regardless of
width, and the current layout is shown as a `[auto]`/`[unified]`/`[split]`
badge in the page title. Switching re-renders the cached diff without running
git again and keeps the cursor, search and comment folds. `DIFFWALK_LAYOUT`
sets the starting layout. Press `w` to toggle ignoring whitespace-only changes:
the diff page (and change list) reload with `git diff -w`, pure whitespace or
indentation edits disappear, and an `[ignore-ws]` badge marks the state.
The tree page's `W` toggles the same view (see Reviewing). Tabs are expanded to four spaces (`--tabs 4`)
instead of delta's eight-space default. User `[delta]` gitconfig is ignored
(`--no-gitconfig`) so its line-number format and layout cannot break
diffwalk's line anchors; the diff colour follows `DIFFWALK_THEME`
(`--dark`/`--light`).

### Bookmarks

On the diff page press `B` to toggle a bookmark on the current code line (the
row shows a `⚑` gutter marker) and `'` to jump to the next bookmark in
(path, line) order, wrapping and opening another changed file when needed.
Bookmarks are stored in the global SQLite database per repository and review
scope (the same scope key review marks and comments use, with the same MR /
range identity rules), so they survive restarts, reloads and file switches;
switching compare mode or range shows that scope's own bookmarks. Stored
bookmarks are kept even when a file's content changes; when the store is
unavailable the session keeps them in memory only. The tree page shows a
`b N` token in each file row that has bookmarks and its review-state filter
(`u`) can show only bookmarked files; toggling `B` in the diff page
updates both immediately.

### Inline comments and export

The diff page has a line cursor (shown with a full-row selection background).
Move it onto any line that has a line number and press `i` — or double-click
an uncommented line — to write a multi-line comment:

- `Enter` saves; `Shift+Enter` inserts a new line (`Ctrl+J` also inserts a
  newline, for terminals that cannot report `Shift+Enter`; `Ctrl+S` saves,
  the same as `Enter`).
- `Esc` cancels without changing anything; if you typed or changed text, the
  first `Esc` asks (`discard unsaved comment?`) and a second `Esc` discards,
  while any other key keeps editing. `Ctrl+C` still quits.
- The editor is rendered inline directly below the code line being edited (or
  its wrapped line group), replacing that line's comment card while open;
  saving or cancelling restores the card. It does not dock at the bottom or
  shrink the diff viewport.
- Arrows, `Home`/`End`, `Backspace` and `Delete` edit; long lines soft-wrap
  like Claude Code's input box (wrapping at word boundaries where possible)
  and the box grows with the comment up to a cap. Readline-style keys work
  too: `Ctrl+A`/`Ctrl+E` (line start/end), `Ctrl+←`/`Ctrl+→` or
  `Alt+←`/`Alt+→` (by word), `Ctrl+W` / `Alt+Backspace` (delete previous
  word), `Ctrl+U` / `Ctrl+K` (kill to line start/end), `Ctrl+Y` (yank),
  and `Ctrl+Z` / `Ctrl+Shift+Z` (undo / redo; consecutive typing is one undo
  step, ended by cursor moves, newlines, deletes and undo/redo). `Ctrl+O`
  opens the current draft in `$VISUAL` (or `$EDITOR`, arguments allowed, e.g.
  `code --wait`) in a temp file and loads the edited text back as one undoable
  edit (`updated from editor`, or `no changes from editor`); without either
  variable it reports `set VISUAL or EDITOR to open an external editor`.
  Pasted multi-line text is inserted as typed.
- Saving empty or whitespace-only text deletes the comment for that line.
- While the editor is open, every printable character goes into the comment —
  page shortcuts such as `q`, `c`, `y`, `/`, `?` do not fire.

Comments are rendered as GitHub-style review cards below the commented line,
aligned with the diff left edge: a complete rounded border, a header with the
tree's comment icon and the line label (`new 42`, or `old 40` for deletions;
`✓ resolved · new 42` when resolved), wrapped body text on a theme-matched comment
background that fills the box interior (following delta's GitHub colours:
`#161b22` on dark terminals, `#f6f8fa` on light ones). Press `z` to fold all comments in the file or unfold them all; double-click a
commented line (or its card) to fold or unfold that single comment. A folded
comment adds no extra row: its code line gets a `CommentLine` highlight
background to show a comment exists there. Use `i` to edit an existing comment
on the cursor line, and `}` / `{` to jump to the next / previous comment in
the file (folded and resolved comments included; a folded comment unfolds as
the cursor lands on it). Press `x` to mark the comment resolved (folded by default, or
shown as a dimmed `✓ resolved · new 42` card when unfolded) or reopen
it, and `d` twice to delete it (the status bar asks for confirmation first). Resolved comments stay visible and persisted but are
skipped by the TUI export and send and by the comment CLI export unless
`--include-resolved` is passed.

Comment counts use three mutually exclusive types with the identity
`total = open + resolved + outdated`:

- **open** — neither outdated nor resolved (what TUI export/send and the
  default comment CLI export include);
- **resolved** — not outdated and marked resolved;
- **outdated** — outdated, whether or not it is marked resolved.

The diff footer shows the current file's counts (`N comments` when all are
open, otherwise `N comments (X open, Y resolved, Z outdated)` with zero types
omitted), and the tree header shows the range summary. The tree row
`resolved/total` fraction counts non-outdated resolved comments in its
numerator and all comments in its denominator; `!N` and the diff footer's
outdated count both use the outdated total.

Each comment is a thread with a globally unique id (eight lowercase base32
characters, e.g. `7k2m6qxa`) that is never reused, its line anchors
(new-side line, or old-side line for deletions), the complete code line text
as it was when the comment was written, the blob hash of the anchored-side
file at that moment (the head side for new-side comments, the baseline side
for old-side comments), and its messages: the root comment followed by any
replies. Every message and the resolved state record who did it — the git
user (`user.name`, falling back to `user.email` then `$USER`) with source
`human` for TUI writes, or the `--as` identity from the comment CLI with
source `claude`. They stay attached across terminal resizes, `f` toggles and
unified/side-by-side switches (in side-by-side layout each side keeps its own
line numbers). Comments and review marks live in the global SQLite database
`~/.diffwalk/diffwalk.db` (`$DIFFWALK_HOME` overrides the directory), keyed by
the repository's git common dir so all worktrees share them.

Press `a` on a line with an active comment to reply to its thread: the reply
editor is the same inline box as the comment editor (soft wrap, editing keys,
mouse reporting off, discard confirmation) and appends a message without
replacing the root. Above the empty input it shows the thread read-only: the
root comment body, then each reply's author/time divider and body (existing
replies cannot be edited), followed by a `reply` divider and the input. When
the history overflows the box cap, the oldest rows collapse into a `… N
earlier lines` marker and the newest rows stay; typing shrinks or hides the
history so the input keeps at least one visible row. An empty reply does not
add a message. Cards show the
comment id, line label, root author (or the resolver after `✓ resolved`) and
every reply, separated by a dim divider rule that carries the reply author
and local time (`author · YYYY-MM-DD HH:MM`). Pressing `x` records the current git user as the
resolver and reopens clear it.

A branch-pair comparison between **two different branches** (a branch base
against the working tree on a checked-out feature branch, or against that
branch's tip) is one review (MR): its comments and review marks are keyed by
`(mode, base branch, feature branch)`, so switching between the working tree,
the branch tip and a historical commit on either branch keeps the same
comments, branch advances (commits, fetches, rebases) never change the key, and
checking out another feature branch isolates them. Every other comparison uses
a range key over resolved endpoints: same-branch comparisons (such as the
`HEAD~n` quick pick, or any comparison inside one branch), commit-only refs and
detached HEAD working trees. The head end of a range key is `WT` when it is the
working tree, so committing does not change the key; commit endpoints use their
resolved hash. `two-dot` and `three-dot` keep separate comment sets.

Each entry records the resolved comparison baseline at its last load — the
base commit for `two-dot`, the merge-base for `three-dot`. When the baseline
advances (for example after `R` fetch updates the base branch), the status bar
reports `base moved <old>..<new> · N comment(s) rechecked` and comments are
rechecked against the new baseline.

When a file changes after a comment was written (for example an agent edits the
worktree in response to review), the comment's state is rechecked on reload or
when the file is loaded:

- **active** — the anchored line still exists, its current full text matches
  the saved line text, and the anchored-side blob hash matches the recorded
  one; active comments are `open` or `resolved`;
- **outdated** — the anchored-side blob changed, the line was rewritten or
  deleted, or the file left the change set. A changed blob marks the comment
  outdated even if a line's text happens to match, so line shifts never leave a
  comment silently anchored to another line. Outdated comments do not render a
  comment card, are ignored by `x` / `d` / `i` / `}` / `{` / `z`, and are
  skipped by export and send.

Files with outdated comments show a warning `!N` after the comment count in
the tree (`N` = all outdated comments, resolved ones included), and the diff
footer counts the current file's outdated comments (`K outdated` inside its
three-type summary). Both match the number of comments in the outdated
processing mode loop. After a reload turns an active comment outdated, the
status bar reports `N comment(s) outdated · m outdated`. Press `m` in the diff
page to enter the outdated processing mode (the diff footer idle hint labels
`m` as `outdated`):
a fixed bottom info card shows the current comment's id, position (`i/n`),
original line label (`was new N` / `was old N`), original code quote and comment
body, while the code area above keeps at least 3 rows. The mode footer lists
the keycap actions and a dim `click pre-attach · double-click attach` note.
Process the comment with:

- `↑`/`↓` or `j`/`k` — move the cursor; on a commentable line the mode enters
  **pre-attach**: a dashed preview card appears below that line (same id,
  original line label, Markdown blockquote `> ` of the original line and
  comment body) while the bottom info card hides. Moving onto a non-commentable
  or already-commented line clears the preview and restores the bottom card;
- `Enter` — confirm the attach to the pre-attached line (same validation as
  before; also works on the cursor line when no preview is shown);
- `}` / `{` — skip to the next / previous outdated comment (wrapping at
  the ends);
- `x` — toggle the comment's resolved state in place: unresolved becomes
  resolved (stays in the outdated type, so `!N` / `K outdated` do not change,
  shown in the mode loop with the green `✓ resolved` style, cannot be
  attached), and a resolved outdated comment is reopened as unresolved. The
  current item stays selected either way;
- `d` twice — delete it (the status bar asks for confirmation first);
- `Esc` / `q` — cancel pre-attach first (back to the bottom info card), or
  leave the mode when not pre-attaching without changing anything.

Resolved outdated comments stay in the mode loop (shown with the same green
`✓ resolved` marker as active resolved comments) so they remain visible,
reopenable and deletable; they cannot be attached. Only `Enter` (attach) and
`d` (delete) remove the current comment from the outdated list: after those
the next outdated comment in the file is loaded immediately and the mode stays
open; when none remain the mode exits. Resolve/reopen (`x`), skip and `Esc`
never advance or change the loop. Skipping never changes comment state. In the mode you can also use the mouse: the wheel
scrolls the diff without moving the cursor; clicking a commentable line moves
the cursor and enters pre-attach; double-clicking a commentable line attaches
directly (equivalent to moving there and confirming). Clicking a non-commentable line or a line that already
carries another comment is refused with a notice.
Press `r` on the diff page to reload the current file and recheck comment state.
Outdated comments are never auto-relocated or auto-resolved; you decide whether
to reattach, resolve or delete each one.

Press `y` on the diff page or the tree page to export every open comment in
the current range. The export is compact Markdown ordered by path
then line. Files are grouped under one heading, each comment carries its id,
line anchors, the quoted source line and the comment body:

```markdown
# diffwalk review comments
repo: scheduler | scope: master...feature/renewal | base: master | head: feature/renewal | compare: two-dot | comments: 1
list with: diffwalk comment list --scope master...feature/renewal
reply with: diffwalk comment reply <id> --as Claude --message <text> [--resolve]
edit with: diffwalk comment edit <id> [--seq N] --as Claude --message <text>
delete with: diffwalk comment delete <id> --seq N --as Claude
resolve with: diffwalk comment resolve <id> --as Claude
leave open: no command needed; reply without --resolve keeps the thread open

## internal/logic/keyword.go

### [7k2m6qxa] new:42 old:40
>         return strings.TrimSpace(v)

**eilianxiao** (2026-12-20T01:00:00Z):
This should preserve leading whitespace; trim only the trailing newline.

**Claude** (2026-12-20T01:05:00Z):
Fixed in the next commit.
```

The export includes every message of each thread with its author, and the
header carries the full scope key for `diffwalk comment list --scope <key>` and
hints that tell an agent how to reply, edit, resolve or leave a comment open through
`diffwalk comment`. The clipboard export, the `.git/diffwalk/comments.md` copy
and the Claude session send all use this same text.

The same text is written to the system clipboard as an OSC 52 escape and saved
to `.git/diffwalk/comments.md` (inside the git dir, never the work tree). The
footer reports how many comments were exported and the copy's path, plus a
non-overlapping skip summary when resolved or outdated comments were left out
(`(M resolved, K outdated skipped)`). With no open comments, `y` does not touch
the clipboard or the copy and says so.

OSC 52 needs a terminal that permits clipboard writes (most local terminals and
SSH clients do). Inside tmux the sequence is wrapped in tmux's passthrough form,
so set `set -g set-clipboard on` (or `allow-passthrough on`) in `tmux.conf`.
The `.git/diffwalk/comments.md` copy always exists as a fallback — it is also
the file to read when a terminal refuses OSC 52.

## Keys

<!-- keymap:start -->
**Navigation (every page)**

| Key | Action |
|---|---|
| `Esc` / `q` | back one level: clear search/filter, close help, diff to its opener (tree or comments overview), tree to repository list, quit at the top level |
| `←` `→` / `Home` `End` / `Ctrl+A` `Ctrl+E` | while typing in a filter or search box: move inside the text (Home/End, Ctrl+A/Ctrl+E), move by word (Ctrl+←/→, Alt+←/→ or Alt+B/F), Backspace/Delete/Ctrl+D remove a character, Ctrl+W/Alt+Backspace delete the previous word, Alt+Delete deletes the next word, Ctrl+U clears to the line start; Enter keeps the query and records it in the input's history ($DIFFWALK_HOME/history.json, kept across restarts), Esc clears it without recording; ↑/↓ browse committed queries (↑ older, ↓ newer, restoring the draft past the newest; editing the text starts a new draft; not the : line-number input) |

**Repository picker (outside a git repository)**

| Key | Action |
|---|---|
| `↑` `↓` / `k` `j` | move between repositories |
| `Ctrl+D` / `PgDn` | half page down |
| `Ctrl+U` / `PgUp` | half page up |
| `Enter` / `l` / `→` | open the repository, or expand a group directory |
| `h` / `←` | collapse the group directory, or go to its parent |
| `Tab` / `Space` | fold or unfold a group directory |
| `Shift+↓` / `Shift+↑` | expand all / collapse all |
| `g` / `G` | first / last row |
| `/` | filter repositories by name or path: space-separated terms all match (AND), !term excludes; type to filter, Enter keeps, Esc clears |
| `r` | rescan repositories |
| `?` | show the keymap |
| `Esc` / `q` | quit the program (clears a kept filter first) |

**Tree**

| Key | Action |
|---|---|
| `↑` `↓` / `k` `j` | move between rows |
| `Enter` / `l` / `→` | open the diff, or expand a directory |
| `←` | collapse the directory, or go to its parent |
| `Space` | toggle reviewed (on a directory: fold it) |
| `V` | toggle all files reviewed (mark every file in the change set, or clear all marks) |
| `Ctrl+D` / `PgDn` | half page down |
| `Ctrl+U` / `PgUp` | half page up |
| `Tab` | fold or unfold the current directory |
| `Shift+↓` / `Shift+↑` | expand all / collapse all |
| `g` / `G` | first / last row |
| `a` | include low-attention files |
| `u` / `U` | filter files by review state: all / unreviewed / reviewed / commented / outdated / bookmarked (U cycles backwards) |
| `o` / `O` | cycle file sort: name / changes / status / low / reviewed / unreviewed (O cycles backwards) |
| `/` | filter files by path: space-separated terms all match (AND), !term excludes; type to filter, Enter keeps, Esc clears |
| `n` / `N` | jump to the next / previous unreviewed file (wraps) |
| `I` | generate default ignore config (press twice to confirm; never overwrites an existing one) |
| `W` | toggle ignoring whitespace-only changes (reloads the change list) |
| `1`–`2` | tree header quick buttons: baseline to working tree, last n commits |
| `b` / `h` | choose base / head ref |
| `c` | switch compare mode (2-dot direct / 3-dot from merge-base) |
| `C` | open the comments overview (all threads in the range, jump/resolve/delete) |
| `y` | export open comments to clipboard and .git/diffwalk/comments.md |
| `Y` | send open comments to a running Claude Code session |
| `r` | reload change list |
| `R` | fetch from all remotes (non-interactive) and refresh refs |
| `Esc` / `q` | back one level: clear the path filter, or back to the repository list (when opened from it), otherwise quit |

**Diff**

| Key | Action |
|---|---|
| `↑` `↓` / `k` `j` | move the line cursor |
| `Space` / `Ctrl+D` / `PgDn` | half page down |
| `Ctrl+U` / `PgUp` | half page up |
| `g` / `G` | top / bottom |
| `:` | jump to a line by file line number (new side first, then old side) |
| `Shift+←` | scroll long diff lines left |
| `Shift+→` | scroll long diff lines right |
| `[` / `]` | previous / next hunk (notices at the first / last hunk or when the file has no hunks) |
| `/` | search in diff: space-separated terms all match a line (AND), !term excludes; type to search, Enter keeps, Esc clears; when the diff has no match, Enter searches the whole file |
| `n` / `N` | next / previous search match (no-op without an active search match) |
| `J` / `K` | next / previous file |
| `f` | whole file vs changed hunks |
| `s` | cycle diff layout: auto / unified / split |
| `w` | toggle ignoring whitespace-only changes |
| `v` | mark the current file reviewed / unreviewed |
| `V` | toggle all files reviewed (mark every file in the change set, or clear all marks) |
| `i` | comment on the current line (or double-click an uncommented line; double-clicking a commented line toggles its fold) |
| `m` | outdated mode: process outdated comments in this file (move/click pre-attach, Enter attach, } next { prev, x resolve (stays), d delete) |
| `a` | reply to the comment thread on the current line |
| `r` | reload the current file and recheck comment state |
| `}` / `{` | next / previous comment in the file (unfolds a folded comment) |
| `z` | fold all comments in the file / unfold all (double-click a commented line or card for one; folded comments leave no extra row and highlight the code line) |
| `x` | mark the comment under the cursor resolved / reopened |
| `d` | delete the comment under the cursor (press twice to confirm) |
| `y` | export open comments to clipboard and .git/diffwalk/comments.md |
| `Y` | send open comments to a running Claude Code session |
| `C` | copy the current code line to the clipboard |
| `1` / `2` / `3` | copy to the clipboard: 1 the code line (same as C), 2 the anchor path:line, 3 the file path |
| `H` | copy the raw unified diff of the hunk under the cursor to the clipboard |
| `D` | copy the current file's full raw diff to the clipboard |
| `B` | toggle a bookmark on the current line (persisted per review scope; bookmarked rows show a marker; the footer B hint shows the file's bookmark count) |
| `'` | jump to the next bookmark (path, line order, wraps; opens the file when needed) |
| `c` | switch compare mode and return to the tree (or the comments overview when the diff was opened from it) |
| `b` / `h` | choose base / head ref and return to the tree |
| `Esc` / `q` | back one level: clear the search query, then return to the tree (or to the comments overview when the diff was opened from it) |

**Comment editor** (open from the diff page with `i` or double-click; `a` opens the reply editor)

| Key | Action |
|---|---|
| `Enter` | save (empty text deletes the comment; in a reply editor an empty reply is not added) |
| `Shift+Enter` | new line (Ctrl+J also inserts one where the terminal cannot report Shift+Enter) |
| `Ctrl+S` | save (same as Enter) |
| `Backspace` / `Delete` | delete before / after the cursor (joins lines at boundaries) |
| `←` `→` `↑` `↓` / `Home` `End` | move by character / wrapped line; Home/End go to line start/end (ctrl+a / ctrl+e also work) |
| `Ctrl+←` `Ctrl+→` / `Alt+←` `Alt+→` | move by word |
| `Ctrl+W` / `Alt+Backspace` | delete the previous word (alt+backspace / alt+delete also work) |
| `Ctrl+U` / `Ctrl+K` | delete to line start / end |
| `Ctrl+Y` | paste the last deleted text |
| `Ctrl+Z` | undo the last edit (consecutive typing is one step) |
| `Ctrl+Shift+Z` | redo the undone edit (needs a terminal that reports Ctrl+Shift+Z separately) |
| `Ctrl+O` | open the comment in $VISUAL/$EDITOR and load the edited text back (undoable) |
| `Esc` | cancel without saving (press twice when the text was modified) |
| `Ctrl+C` | quit diffwalk (press twice when the text was modified) |

**Comments overview** (open from the tree page with `C`)

| Key | Action |
|---|---|
| `↑` `↓` / `k` `j` / `g` `G` | move between comment rows |
| `Ctrl+D` / `PgDn` | half page down |
| `Ctrl+U` / `PgUp` | half page up |
| `Enter` / `l` / `→` | jump to the comment's diff line |
| `/` | filter comments by path, text (root or replies) or author (any message): space-separated terms all match (AND, each term may hit any field), !term excludes; type to filter, Enter keeps, Esc clears |
| `o` / `O` | cycle comment sort: path / status / updated / unresolved / open / outdated / replies / author (O cycles backwards) |
| `s` / `S` | cycle comment state filter: all / open / resolved / outdated / unresolved (S cycles backwards) |
| `f` | show only unresolved comments (open + outdated) from all; clears any other state filter back to all |
| `e` | edit the selected comment's root message (inline editor) |
| `a` | reply to the selected comment thread (inline reply editor) |
| `x` | mark the selected comment resolved / reopened (with a text or state filter active: every visible comment) |
| `d` | delete the selected comment (press twice to confirm; with a text or state filter active: every visible comment) |
| `X` | delete every visible comment in one confirmation (press d to confirm) |
| `y` | export open comments to clipboard and .git/diffwalk/comments.md (with a text or state filter: the visible rows) |
| `Y` | send open comments to a running Claude Code session (with a text or state filter: the visible rows) |
| `r` | reload the change list and re-read comments and outdated state, keeping the filter, sort and selected comment |
| `Esc` / `q` | clear a kept filter first, otherwise back to the tree |

**Claude session picker** (open from the diff or tree page with `Y`)

| Key | Action |
|---|---|
| `↑` `↓` / `k` `j` / `g` `G` | move between running sessions |
| `Ctrl+D` / `PgDn` | half page down |
| `Ctrl+U` / `PgUp` | half page up |
| `Enter` / `l` / `→` | send comments to the selected running session |
| `/` | filter sessions by name, path or session id: space-separated terms all match (AND), !term excludes; type to filter, Enter keeps, Esc clears |
| `r` | rescan running sessions |
| `Esc` / `q` | back to the previous page without sending (clears a kept filter first) |

**Help overlay** (open with `?`)

| Key | Action |
|---|---|
| `/` | search the keymap: space-separated terms all match (AND), !term excludes; type to filter, Enter keeps, Esc clears |
| `↑` `↓` / `k` `j` / `PgUp` `PgDn` / `g` `G` | scroll the help (PgUp/PgDn half page, g/G first/last) |
| `Esc` / `q` / `?` | clear a kept search query first, then close help |
| `Tab` / `Shift+Tab` | jump to the next / previous help section |

**Ref picker**

The picker opens with the **commit column** focused (the child list you act
on); the branch column stays visible and one click or `Tab` away.

| Key | Action |
|---|---|
| `↑` `↓` / `k` `j` | move within the focused column |
| `Ctrl+D` / `PgDn` | half page down in the focused column |
| `Ctrl+U` / `PgUp` | half page up in the focused column |
| `g` / `G` | first / last row |
| `Tab` / `←` / `→` / `l` | switch column (opens focused on commits) |
| `/` | fuzzy search branches (type to filter, Enter keeps, Esc clears; Enter again picks) |
| `Enter` | pick the branch or commit under the cursor |
| `b` / `h` | switch between base and head |
| `r` | reload branches and the current branch's commits |
| `Esc` / `q` | back to the tree (leaves search first) |
| `Backspace` | delete the character before the cursor (the shared input editing keys in Navigation also work) |

**Mouse**

- **Click** — select a row; double-click it to open the diff or fold the directory; in the ref picker, click a branch to load its commits.
- **Double-click** — open an uncommented line's editor, toggle a commented line or card fold, send to a session, or pick a branch's default ref (its latest commit, or the working tree when editing the head on the checked-out branch) or a commit.
- **Hover** — highlight rows, picker columns and header chips (lighter than the selected row).
- **Wheel** — scroll the viewport on any list page without moving the cursor; in the ref picker it scrolls the column under the pointer.
- **Header** — click a ref chip to pick that ref; click a quick button to edit it, double-click to apply.
- **Shift+drag** — select text with the terminal; while the comment editor is open mouse reporting is off, so just drag to select and copy.
<!-- keymap:end -->

The help screen (`?`) shows the same keymap (plus a `repo status` legend whose
columns line up with the key columns): section headings are compact bold accent
`▸ name` labels (no full-width rule), sections (and the legend) are separated
by a blank line, and the unfiltered page opens with a `sections:` guide
listing every section (wrapped to the terminal width, never clipped, with
continuation rows indented under the `sections: ` prefix and a trailing
` ·` marking each wrap). `Tab` / `Shift+Tab` jump to the next / previous
section (wrapping); the footer shows `tab sections` alongside `/ search` and
`esc close`. Keys are bold and indented note rows are dim. Long descriptions
wrap to the terminal width with continuation lines aligned under the description
column. `/` filters to matching keys and descriptions (matched substrings are
highlighted; Enter keeps the filter, Esc clears it without closing help), the
title shows `N keys` or `M/N keys` while filtering, and the search input shows
a `_` cursor after the query in the footer; help scrolls when the terminal is
too short for it and closes with `Esc`.

`diffwalk --help` (also `-h`, `-?`, `?` and `help` / `help ?`) is a compact reference in titled sections (`USAGE`,
`COMMANDS`, `OPTIONS`, `ENVIRONMENT`, `FILES`, `EXAMPLES`) with one line per
command, modelled on `gh --help` and `bat --help`; it points at
`diffwalk <command> --help` and does not dump the keymap. The full key
reference lives in `diffwalk help keys` (the same single-source table as the
`?` overlay and the README key tables below; it opens with a title line and
a `sections: …` index of the same section order as the `?` guide, then a
`KEYS` heading and the per-section rows); `diffwalk help <command>`
prints a command group's usage. Every usage text wraps to the output width:
`COLUMNS` when set (clamped to 60–120), otherwise 100 columns. Long synopsis
lines break between `[...]` option groups (continuation rows indented four
spaces), long descriptions (including `DIFFWALK_*` / `NO_COLOR` and file
paths) word-wrap with continuation rows aligned to the description column, and
no text is truncated; the README key tables below stay single-line.

Unknown subcommands, flags and help topics name the closest match when one is
close enough (case-insensitive edit distance, at most two suggestions), for
example `diffwalk comment lis` prints `unknown subcommand "lis" (did you mean
"list"?)` and `diffwalk comment list --jason` prints `unknown flag --jason (did
you mean --json or --jsonl?)`; exit code stays 2 and a far-off name suggests
nothing. The same applies to top-level options: `diffwalk -V` prints
`unknown option: -V (did you mean -v or --version?)` and `Run "diffwalk --help" for usage.`
(exit 2) instead of forwarding the flag to git; `--` ends option parsing so a
ref starting with `-` can still be given. A first positional that is not a
resolvable base ref (for example the misspelled subcommand `diffwalk commet`)
fails the same way with `unknown subcommand or ref: "commet" (did you mean
"comment"?)` and the help hint (exit 2) instead of git's `unknown revision`
message; a branch, tag or rev expression with that name is still accepted as
a ref, and after `--` a ref whose name starts with `-` is resolved to its
commit hash before it reaches git. A second positional (head ref) is
validated as a single commit ref and reports `unknown ref: "<arg>"` (with
the same did-you-mean suggestion and exit code 2; an empty head means the
working tree, and a range such as `a..b` is rejected); `--debug-diff`
rejects an unknown base or head ref the same way instead of printing git's
ambiguous-argument message, and an empty repository reports `this repository
has no commits yet` there too.

On a colour terminal (not redirected, `NO_COLOR` unset) the help is styled in
the same two-tone scheme as clap/gh: the title line is bold, the upper-case
section headings (`USAGE`, `COMMANDS`, `OPTIONS`, `ENVIRONMENT`, `FILES`,
`EXAMPLES`, `NOTES`, …) and the definition keys (flags, environment/file
keys, subcommand names) are bold cyan, the command words of a `USAGE` line
are bold, and descriptions stay in the default colour; `help keys` styles its
titles and key column the same way and renders indented notes dim. ANSI
escapes add no display width, so wrapped and aligned text is identical to the
plain output; pipes, files and `NO_COLOR=1` always get the plain text.

The bottom line of every page is the status bar. Action results that are
already visible on screen (saving, deleting, resolving or reopening, skipping
an outdated comment, folding, switching compare mode, leaving the outdated
mode) are not echoed as temporary notices; errors, rejections, export/send
results, `review invalidated`, newly outdated counts and `reattached ...`
still appear for about 3 seconds. While a tree, diff, ref or
session list is loading, or when an operation or error happens (reload failed,
ignore config unreadable, export result, comment saved/deleted/resolved, and so
on), the status bar shows that feedback instead of the key hint and the page
body never gains an extra line. Key hints use keycaps (bold key, dim
description); while the tree's `n` input is open the footer shows the input
hint (`type n  ⏎ apply  Esc cancel`). A confirmation prompt (deleting a comment or comment
batch, generating the default ignore config, discarding or quitting a modified
editor) shows a coloured `[confirm]` badge at the left — red for deletions,
amber for the rest — and the question in the same warning colour followed by
keycap actions (`d confirm · any other key cancel`). Short-lived notices are colour-coded
by outcome — failures in red, refusals, no-ops and cancellations in amber,
successful actions (copied, exported, marked, cleared, bookmarked, sent,
updated from editor, fetch results, …) in green, and anything else in the neutral body colour; they
disappear on their own after about 3 seconds, while errors stay until a later
successful action clears them. The right-hand position/count
readout stays visible (including the ref picker's focused-column
`cursor/total` and filter count).

## The ref picker

`b` and `h` open the base and head pickers. Both have the same shape: the
branches on the left, the commits of the selected branch on the right.

```
 refs › base ref                                          b ‹master› ... h ‹feature/renewal›
 branches                                │  commits  in master
   feature/renewal                       │  * 9bb61c1  Alice Chen  3 weeks ago  initial import
 * master                                │
```

- `enter` on a branch chooses **the branch** (its tip); `enter` on a commit
  chooses that commit. To compare two branches, pick each one in its own
  picker — no trip through the commit column is needed.
- The picker opens focused on the commit column. The wheel scrolls whichever
  column the pointer is over, without moving that column's cursor or the
  keyboard focus.
- The commit column loads one page at a time, sized to the visible rows
  (never a fixed cap). Move near the bottom of the loaded list or wheel down
  to the end and the next page loads, until the history is exhausted.
  Switching branches, changing the branch filter or pressing `r` resets the
  commit list to its first page; a taller terminal after a resize loads more
  rows to fill the column. `r` reloads the branch list and the current
  branch's commits while keeping the picker open.
- The value the side currently points at is marked `*`, in whichever column it
  lives — a branch, a commit, or the working-tree row. A side that names only a
  branch points at that branch's tip, so the top commit row carries the mark.
- The checked-out branch is marked `●`, so `*` never means two things.
- Remote prefixes (`origin/`) are drawn italic and faint. Remote branches are
  listed even when a local branch has the same short name, because `master` and
  `origin/master` are different intentions.
- Each side remembers its **branch and commit together**. A commit reachable
  from several branches reopens on the branch you chose it from, with the cursor
  already on that commit.
- **Working tree** is the first row of the commit column, not a branch: it is a
  state, not a ref. Choosing it returns that side to the default.
- `/` fuzzy-searches the branches: `rtw` finds
  `origin/feature/retro_review-workflow`. Matches are ranked by how early and how
  tightly the characters line up, and the matched characters in each branch
  row are shown in bold accent colour. While searching, any printable character
  (including `?`, `b`, `h`, digits and non-ASCII) goes into the query instead of
  triggering shortcuts; `Backspace` deletes, `Enter` accepts the query keeping
  the filtered list (a second `Enter` picks the row), and `Esc` clears the
  search first and then backs out. Tree path filter and diff search follow the
  same text-input rules.

In range chips, a branch at its tip reads `name`; a pinned historical commit
reads `name@hash`, plus `⇣N` when the commit is N behind the branch tip, and a
commit-only endpoint reads just the short hash. The header keeps showing only
the current view suffix outside `‹›` for MR chips.

## Repository picker

Shown instead of the diff view when diffwalk starts outside a git work tree.
The list is a directory tree: intermediate group directories are collapsible
nodes, repositories are leaves. Directories use folder icons and repositories
use a dedicated repository icon. Each repository row shows its name, current
branch, and status markers (starship/p10k style, each independently coloured):

| Marker | Meaning |
|---|---|
| `+ n` | staged changes |
| `! n` | unstaged changes (including conflicts) |
| `? n` | untracked files |
| `⇡ n` | commits ahead of upstream |
| `⇣ n` | commits behind upstream |
| `@h` | detached HEAD (short hash) |
| `(no commits)` | repository has no commits yet |

A clean repository in sync with its upstream shows no status marks after the
branch name — the absence of markers is the clean signal.

Press `/` to filter the list by repository name or path (case-insensitive;
space-separated terms must all match, each hitting the name or path, and a
`!term` term excludes repositories carrying it; matching
repositories keep their group directories, matched characters in the
repository name are shown in bold accent colour, Enter keeps the filter, Esc
clears it). While a filter is kept the footer shows the filtered
actions (`edit filter`, `esc clear`) instead of the folded-tree hint, because
the filtered view lays every group open. The initial scan shows
`scanning repositories…` in the status bar until the first result arrives. Selecting a repository with `Enter` enters the normal
diffwalk view for it; `Esc` / `q` steps back one level: the diff returns to
the tree first, then the tree returns to the picker (a kept filter is cleared
before the picker itself quits). Review marks and comments are stored per repository in the global
`~/.diffwalk/diffwalk.db`, so they are kept across visits.

## Comments overview

Press `C` on the tree page to open a flat list of every comment thread in the
current range, ordered by path and line: each row shows `path:line`, its
status (`open`, `resolved` or `outdated`), the root author, a one-line summary
and the message count. `↑`/`↓` (or `k`/`j`), `Ctrl+D`/`PgDn`, `Ctrl+U`/`PgUp`
and `g`/`G` move through the list; `/` filters by path, text or author
(space-separated terms all match — AND — with each term hitting any field, and
`!term` excluding threads whose fields carry it;
text and author match the root message and every reply, so a keyword or
author that appears only in a reply finds the thread; matched characters are
highlighted; `Enter` keeps the query, `Esc` clears
it), `s`/`S` cycle a state filter (all / open / resolved / outdated /
unresolved, where unresolved is open + outdated) and `f` jumps to unresolved
from all / clears any state filter back to all; the two filters combine,
the title appends `<state> only`, the footer badge shows `state: <state>`, and
`Esc` clears the query first, then the state filter, then returns to the tree.
The title carries the total count (and `N of M` while filtered) followed by
the visible rows' status breakdown `open N · outdated N · resolved N` (omitted
when nothing is visible; it follows the text and state filters).
`a` opens the inline reply editor for the selected thread (the same editor
as the diff page's `a`: thread history above the input, `Enter` saves,
empty replies are ignored, `Esc` cancels; the box renders at the bottom of
the overview and the cursor stays on the thread after saving). `e` opens the
same inline editor prefilled with the thread's root message (`Enter` replaces
the root text while keeping id, replies and resolved state; an empty save
deletes the comment; `Esc` cancels, asking again when the text was changed).
`r` reloads the change list and re-reads comments and outdated state like the
tree's `r` (the footer shows `reloading…` while it runs); afterwards the
overview keeps its text filter, state filter, sort and selected comment
(matched by path and id; when that row is gone the cursor resets to the first
row). `r` does nothing
while a filter input, confirmation prompt, help overlay or editor is open.
`o`/`O` cycle the row order between `path` (default: path, line, created, id),
`status` (open, outdated, resolved, then path order), `updated` (most
recently updated first — newest-first, unlike the CLI's ascending `--sort
updated`), `unresolved` (open and outdated before resolved), `open` (open
first), `outdated` (outdated first), `replies` (most messages first) and `author`
(root author ascending, blank as `unknown`);
ties fall back to path order; the cursor stays on the selected comment by
path and id and a
non-default sort shows `o sort: <mode>` in the footer. The sort survives a
jump to the diff and back. `Enter` jumps to the comment's line in the diff (unfolding a folded
comment) and `Esc`/`q` on that diff returns to the overview with the filters,
state filter, sort and selected comment kept (opening a diff from the tree
still returns to the tree); `x` resolves or reopens it in place; `d` deletes it (press twice to
confirm); `y` and `Y` use the same export and Claude-session send paths as the
diff page, and with a text or state filter active they export/send only the
visible rows (resolved rows stay rendered when the state filter shows them,
both the export and the `sent` notices carry a `(filtered)` suffix with the
visible count, and an empty visible set shows
`no visible comments to export` / `no visible comments to send`; a diff
opened from a filtered overview still sends the normal open comments). With a
text or state filter active, `x` and `d` act on every
visible comment instead of the selected row: `x` resolves all visible comments
(or reopens all when every visible row is already resolved) and `d` arms a
batch delete confirmation showing the count; `X` arms the same batch delete
for every visible comment even without a filter. Batch resolve and delete run
in one store transaction, so a missing or concurrently deleted comment rolls
the whole batch back with a notice, and a successful batch shows the count
(`resolved N comments`, `reopened N comments`, `deleted N comments`). `Esc`/`q`
return to the tree; the mouse selects, double-clicks to jump and wheels the
list.

## Comment CLI

`diffwalk comment` lets an agent (or a script) read and update review comments
through the same SQLite database the TUI uses, while the TUI is running:

```bash
diffwalk comment list [--json|--jsonl|--count [--json]] [--sort path|line|created|updated|status|replies|author|unresolved|open|outdated] [--reverse] [--limit N] [--offset N] [--status open|resolved|outdated|unresolved]... [--path PATH]... [--author NAME]... [--text SUBSTR]... [--since TIME] [--until TIME] [--scope KEY] [--base REF] [--head REF] [--compare MODE]
diffwalk comment export [--json|--jsonl|--diff] [--include-resolved] [--exclude-outdated] [--include-patch] [--out FILE] [--status open|resolved|outdated|unresolved]... [--path PATH]... [--author NAME]... [--text SUBSTR]... [--since TIME] [--until TIME] [--scope KEY] [--base REF] [--head REF] [--compare MODE]
diffwalk comment sessions [--json|--jsonl] [--match QUERY]
diffwalk comment send --to SESSION [--dry-run] [--json] [--status open]... [--path PATH]... [--author NAME]... [--text SUBSTR]... [--scope KEY] [--base REF] [--head REF] [--compare MODE]
diffwalk comment scopes [--json|--jsonl] [--empty] [--match QUERY] [--sort updated|comments|bookmarks|key] [--reverse] [--limit N] [--offset N] [--prune [KEY]... [--dry-run] --as Claude]
diffwalk comment summary [--json|--jsonl] [--by-dir [--depth N]|--by-author] [--stale [--by-dir [--depth N]]] [--sort path|total|open|resolved|outdated|unresolved|author|updated] [--reverse] [--limit N] [--offset N] [--status open|resolved|outdated|unresolved]... [--path PATH]... [--author NAME]... [--text SUBSTR]... [--since TIME] [--until TIME] [--scope KEY] [--base REF] [--head REF] [--compare MODE]
diffwalk comment review [--json|--jsonl|--markdown [--out FILE]] [--check] [--sort path|size|added|deleted|status|low|reviewed|unreviewed|comments|open|outdated|unresolved|bookmarks] [--reverse] [--limit N] [--offset N] [--ignore-whitespace|--no-ignore-whitespace] [--status open|resolved|outdated|unresolved]... [--path PATH]... [--author NAME]... [--text SUBSTR]... [--since TIME] [--until TIME] [--base REF] [--head REF] [--compare MODE]
diffwalk comment show <id>... [--json|--jsonl] [--scope KEY] [--base REF] [--head REF] [--compare MODE]
diffwalk comment reply <id> --as Claude --message "fixed in a.go" [--resolve|--reopen] [--dry-run] [--json]
diffwalk comment reply --stdin --as Claude [--resolve|--reopen] [--dry-run] [--json]  # batch JSONL {"id","message"}
diffwalk comment edit <id> [--seq N] --as Claude --message "clarified wording" [--dry-run] [--json]
diffwalk comment edit --stdin --as Claude [--dry-run] [--json]  # batch JSONL {"id","seq","message"}
diffwalk comment add --path PATH (--new N | --old N) --as Claude --message "missing error check" [--dry-run] [--json]
diffwalk comment add --stdin [--message TEXT] --as Claude [--dry-run] [--json]  # batch JSONL {"path","new"|"old","message"}
diffwalk comment move <id> --path PATH (--new N | --old N) --as Claude [--dry-run] [--json]
diffwalk comment move --stdin --as Claude [--dry-run] [--json]
diffwalk comment resolve <id>... [--all [--path PATH]... [--author NAME]... [--text SUBSTR]... [--since TIME] [--until TIME]] [--dry-run] [--json] [--scope KEY] [--base REF] [--head REF] [--compare MODE] --as Claude
diffwalk comment resolve --stdin --as Claude [--dry-run] [--json]  # batch JSONL {"id","resolve"}
diffwalk comment reopen <id>... [--all [--path PATH]... [--author NAME]... [--text SUBSTR]... [--since TIME] [--until TIME]] [--dry-run] [--json] [--scope KEY] [--base REF] [--head REF] [--compare MODE] --as Claude
diffwalk comment reopen --stdin --as Claude [--dry-run] [--json]  # batch JSONL {"id","resolve"}
diffwalk comment delete <id>... [--all [--status open|resolved|outdated|unresolved]... [--path PATH]... [--author NAME]... [--text SUBSTR]... [--since TIME] [--until TIME]] [--dry-run] [--json] [--scope KEY] [--base REF] [--head REF] [--compare MODE] --as Claude
diffwalk comment delete <id> --seq N --as Claude [--dry-run] [--json]
diffwalk comment delete --stdin --as Claude [--dry-run] [--json]  # batch JSONL {"id","seq"}
```

`diffwalk comment --help` prints a compact overview (USAGE, a one-line
COMMANDS table, shared OPTIONS, write and read-only conventions);
`diffwalk comment <subcommand> --help` prints that subcommand's own USAGE,
OPTIONS (one definition row per flag) and NOTES, and `diffwalk help comment
<subcommand>` prints the same text. The other command groups (`mark`, `bookmark`,
`ignore`, `config`, `completion`) answer `<group> <sub> --help` and
`diffwalk help <group> <sub>`: `comment`, `mark`, `bookmark`, `ignore` and
`config` print that subcommand's own USAGE, OPTIONS and NOTES, while
`completion` prints its usage forms plus its notes from the group help, ending
with a pointer to `diffwalk <group> --help`.
Every subcommand above accepts `-h` /
`--help` anywhere on its command line with exit 0 (without touching a
repository, the database or the config file).

- `edit --stdin` reads JSONL rows `{"id","seq","message"}` (blank lines
  skipped; `seq` defaults to 1, the root message; `id` required and `message`
  non-empty; each `(id, seq)` may appear once). `--stdin` rejects positional
  ids, `--message` and `--seq` (exit 2). All rows are validated before writing
  and the edits are applied in one transaction: a bad row or duplicate edit
  exits 2, an unknown comment or message seq exits 1 naming the line and
  rolls the whole batch back. Text prints one `edited <id> (message N,
  open|resolved)` line per edit; `--json` prints an array of comment objects.
- `reply --stdin` reads JSONL rows `{"id","message"}` from standard input
  (blank lines skipped; `id` required, `message` non-empty; the same id may
  appear on several rows and each row appends the next reply). `--stdin`
  rejects positional ids and `--message` (exit 2); `--resolve`/`--reopen`
  still apply to the whole batch. All rows are validated before writing and
  the replies are appended in one transaction: a bad row exits 2 with a
  `line N:` prefix, an unknown or foreign id exits 1 naming the line and
  rolls the whole batch back. Text prints one `replied to <id> (message N,
  open|resolved)` line per reply; `--json` prints an array of comment objects
  with `outdated` derived from the current work tree.
- `sessions` lists the running Claude Code sessions that `send` (and the TUI
  `Y` picker) can deliver to, using the same registry discovery
  (`$CLAUDE_CONFIG_DIR/sessions`); each text line shows the display name,
  session id, status and `~`-shortened working directory, with
  `(not sendable)` when no auth key is published (`no running Claude
  sessions` when none). `--json` outputs `pid`/`sessionId`/`name`/`cwd`/
  `status`/`sendable`; `--jsonl` prints one compact session object per line
  in the same order (empty output when none; mutually exclusive with `--json`,
  exit 2); `--match QUERY` filters case-insensitively by name,
  directory or session id (space-separated terms must all match; `!term`
  excludes sessions carrying it). A display
  name or working directory containing whitespace is quoted in the text
  rows (JSON keeps the raw values).
- `send --to TARGET` exports the same open-comment Markdown as `export`
  (applying `--status`/`--path`/`--author`/`--text` and the scope flags) and
  delivers it to a running session: `--to` is matched against a full session
  id first, then the display name (case-insensitive), session id prefix or
  PID (no match or several matches exit 1 naming the candidates); `--status`
  accepts only `open`. It writes
  `.git/diffwalk/comments.md` before sending, keeps the copy when the send
  fails, and speaks the same socket protocol and timeout as the TUI (it never
  starts a Claude process). `--dry-run` resolves the target and text without
  writing or connecting; with no open comments it exits 1 and sends nothing.
  `--json` prints `action`/`session`/`sessionId`/`pid`/`copy`/`count` (plus
  `dryRun` and an empty `copy` under `--dry-run`).

- `resolve` and `reopen` take one or more comment ids (space or comma
  separated) and apply them in a single transaction: a missing id rolls back
  the whole batch and exits 1. `--all` resolves every open comment (or
  reopens every resolved non-outdated comment) in the evaluated scope, needs
  a derivable scope so outdated state is known, is mutually exclusive with
  explicit ids, accepts the same `--path`, `--author` and `--text` filters as
  `list`/`export`, and prints `no open comments` / `no resolved comments`
  when nothing matches. Explicit-id mode rejects scope flags (`--scope`/
  `--base`/`--head`/`--compare`/`--path`/`--author`/`--text`) with exit code 2, and a
  missing id is named in the error. `--json` outputs `{action, scope, ids, count}` (scope is the common
  scope of the ids in explicit-id mode when they all share one). `--dry-run`
  previews the same selection without writing anything: text says
  `<id> would be resolved/reopened by <actor>`, explicit ids are still checked
  for existence (a missing id exits 1 and names it), `--json` adds
  `"dryRun": true` (normal-mode JSON has no such field), and no comment,
  scope or mark row changes (like the read commands, opening the shared
  database may create and register it on first use).
  `resolve --stdin --as NAME` / `reopen --stdin --as NAME` read JSONL rows
  `{"id":"..."}` (apply the subcommand action) or `{"id":"...","resolve":true|false}`
  (per-row override: true resolves, false reopens) from standard input and
  apply them in input order in one transaction: rows are validated first (id
  required, `resolve` a boolean when present, unique ids, no unknown fields,
  empty input exits 2) and a missing or foreign id rolls the whole batch back
  with exit code 1 naming the input line and `batch rolled back, nothing
  changed`. `--stdin` rejects positional ids, `--all` and the `--all`-only
  flags with exit code 2; text prints `<id> resolved by <actor>` or
  `<id> reopened by <actor>` per row and `--json` prints the array of comment
  objects. `--dry-run` with `--stdin` opens the store read-only, checks every
  row (a missing id exits 1 naming the line (`nothing changed`) and changes nothing) and prints
  `<id> would be resolved|would be reopened by <actor>` per row (with
  `--json`, the array of current comment objects).
- Every write command requires `--as <name>`; for `reply`, `resolve` and
  `reopen` that name becomes the message/resolver author with source `claude`,
  while `edit` keeps the root message's original author and source (it only
  requires `--as`). TUI writes use the git user with source `human`.
- `add` creates a new inline thread on a line of the current range's raw
  unified diff: `--path` must be a changed file and `--new N` (new side) or
  `--old N` (old side) a line in that file's diff (context lines, additions and
  deletions; the two flags are mutually exclusive). The quote is the complete
  diff line text (tabs and trailing spaces kept) and the blob is the anchor
  side's hash; context lines record both old and new anchors, additions only
  new, deletions only old. A line that already carries a comment is rejected
  with exit code 1 naming the existing id (active comments suggest `reply`,
  outdated ones suggest resolving or deleting in the TUI `m` mode first).
  The range must be derived from the work tree, so `--scope` is rejected
  (`--base`/`--head`/`--compare` work); the message may be read from standard
  input with `--message -`, and `--json` prints the same comment object as
  `show --json`. `--dry-run` (single or `--stdin`) runs every validation
  (actor, target line, duplicate anchor, anchor conflict) with the store
  opened read-only and creates nothing: text prints `would add (<path> <loc>,
  open)` per comment (batch rows in input order) and `--json` prints a
  preview comment object whose `id`/timestamps are empty and `resolved` is
  false (a batch prints an array). `add
  --stdin` reads JSONL rows
  `{"path":"a.txt","new":2,"message":"..."}` (or `"old"` instead of `"new"`;
  blank lines skipped) from standard input and creates the whole batch
  atomically: every row is validated before anything is written, a missing
  row message falls back to `--message`, and duplicate anchors, conflicts or
  a failed write leave no partial comments (`--message -`, `--path`, `--new`
  and `--old` are rejected with `--stdin`; input errors exit 2 and path or
  conflict errors exit 1 naming the input line). Text prints one
  `added <id> (<path> <loc>, open)` line per comment and `--json` prints an
  array of comment objects.
- `move` reattaches an existing comment to another line of the current range's
  diff using the same `--path`/`--new`/`--old` rules as `add`: its quote and
  blob follow the target line while the id, messages and resolved state stay.
  The comment must belong to the derived scope; a target line already carrying
  another comment is rejected with exit code 1 naming that id. Text output is
  `moved <id> (<path> new N)` (or `old M`), `--json` prints the same object as
  `show --json`. The path may differ from the comment's file (the thread
  moves to the other file). `move --stdin` reads JSONL rows
  `{"id":"c-...","path":"a.txt","new":2}` (or `"old"` instead of `"new"`;
  blank lines skipped) from standard input and moves the whole batch
  atomically: every row is validated first (unknown id, scope mismatch,
  duplicate id or target anchor, anchor conflict), and the updates are
  applied in one transaction so any error leaves no partial moves
  (`--path`/`--new`/`--old`/`--scope` and positional ids are rejected with
  `--stdin` with exit 2; input errors exit 2 and id/scope/conflict errors
  exit 1 naming the input line). Text prints one `moved <id> (<path> <loc>)` line per
  comment and `--json` prints an array of comment objects. `--dry-run` (single
  or `--stdin`) runs every validation (actor, comment and scope, target line,
  anchor conflict) with the store opened read-only and leaves anchors
  unchanged: text prints one `would move <id> (<path> <loc>)` line per
  comment (batch rows in input order) and `--json` prints the original
  comment object or, for a batch, an array of them.
- `delete` takes one or more ids (space or comma separated, duplicates
  dropped in order) and removes the threads atomically: a missing id rolls the
  whole batch back with exit code 1 naming it. `delete --all` deletes every
  comment in the derived scope matching the same `--status`/`--path`/
  `--author`/`--text` filters as `list` (resolved and outdated included),
  requires a derivable scope, is mutually exclusive with explicit ids and
  prints `no comments` when nothing matches; explicit-id mode rejects
  `--scope`/`--base`/`--head`/`--compare` and the filter flags with exit
  code 2 (`only applies with --all`). `--dry-run` previews the selection as
  `<id> would be deleted by <actor>` without deleting; `--json` outputs
  `{action, scope, ids, count}` with `"dryRun": true` for a preview. `delete
  <id> --seq N` (N >= 2) removes one reply message instead: the root message,
  the other replies, authors, timestamps and resolved state stay, and the
  remaining messages keep their original seq (no renumbering). `--seq 1` is
  rejected with exit code 2 (`cannot delete the root message`); a non-positive,
  non-numeric, missing or empty `--seq` exits 2, and a seq past the thread
  exits 2 naming the missing message and the thread's message count; an
  unknown id exits 1. `--seq` needs exactly one id, `--as`, and rejects
  `--all`, `--scope`/`--base`/`--head`/`--compare` and the
  `--all`-only filters with exit code 2. Text output is
  `deleted <id> message N (<K> messages)` (K = remaining messages) and
  `--json` prints the remaining comment object in the `show --json` shape.
  `--dry-run` checks the comment and message seq exist (same exit codes:
  1 for unknown id, 2 for a missing seq) with the store opened read-only
  without deleting: text prints `<id> message N would be deleted by <actor>
  (<K> messages)` and `--json` prints the comment object without that
  message.
  `delete --stdin --as NAME` reads JSONL rows `{"id":"..."}` (delete the
  whole thread) or `{"id":"...","seq":N}` (N >= 2, delete that reply
  message) from standard input and applies them in input order in one
  transaction: every row is validated first (id required, seq an integer
  >= 2, duplicate `(id, seq)` rows rejected, empty input exits 2) and any
  missing id, root-message seq or missing message rolls the whole batch back
  with exit code 1 naming the input line and `batch rolled back, nothing
  deleted`. `--stdin` rejects positional ids, `--all`, `--seq`
  and the `--all`-only flags with exit code 2; text prints `<id> deleted`
  or `deleted <id> message <seq> (<n> messages)` per row and `--json` prints
  the array of comment objects. `--dry-run` with `--stdin` opens the store
  read-only, simulates the rows in input order (a thread deleted earlier is
  gone for later rows; message rows accumulate the remaining count) and
  deletes nothing: text prints `<id> would be deleted by <actor>` or `<id>
  message <N> would be deleted by <actor> (<K> messages)` per row and
  `--json` prints the array of comment objects as they would look after each
  row.
- `reply` appends a message to the thread (`--message -` reads standard input
  for multi-line replies) and may resolve or reopen in the same transaction;
  without those flags the comment stays in its current state. `edit` replaces
  the root message in place (same `--message -` stdin form; an empty body
  exits 2) and keeps the id, anchor, author, every reply and the resolved
  state. `edit --seq N` edits message N instead (`1` is the root, `N >= 2` a
  reply), keeping the other messages, authors and timestamps; a non-positive
  or non-numeric `--seq` exits 2, and a seq past the thread's message count
  exits 2 naming the missing message and the thread's message count.
  `reply --json` and `edit --json` print the updated comment object in the
  same shape as `show --json`. `reply --dry-run` and `edit --dry-run` (single
  or `--stdin`) run every check with the store opened read-only and write
  nothing: text prints `<id> would reply (message N, open|resolved)` or `<id>
  would be edited (message N, open|resolved)` per row (batch rows in input
  order; same-id reply rows get ascending seqs) and `--json` prints the
  simulated comment object or array (reply appends the new message and
  applies `--resolve`/`--reopen`; edit replaces the target message body;
  outdated matches `show --json`).
- `list` accepts `--status open|resolved|outdated|unresolved` (repeatable or
  comma-separated) to filter by the same three mutually exclusive types the
  counts use; `unresolved` is a convenience expansion to `open` + `outdated`
  (the same pair `review --check` counts as pending), so `--status unresolved
  --status resolved` covers all comments; `send` still accepts only `open`
  and rejects `unresolved`; an unknown value exits with code 2, and filtering
  requires a derivable scope so outdated state is known. `list` and `export` also accept
  a repeatable or comma-separated `--path PATH` that keeps only comments whose
  path equals PATH or sits under that directory prefix (`dir`, `dir/`,
  `dir//` and `./dir` match `dir/b.txt`, not `dirty.txt`). A `--path` value
  carrying `*`, `?` or a `[...]` character class (a `[` with a closing `]`)
  is instead a gitignore-style glob with the same semantics as
  `mark add --path` / `stats --path` (`*`/`?`/`[...]` within one path
  segment, `**` across segments, case-sensitive, leading `./` ignored;
  e.g. `--path '**/*_test.go'` or `--path 'pkg/*'`); each flag is one whole
  pattern when it is a glob, so a comma inside `[...]` (like
  `--path 'pkg/x[_,]*'`) stays part of the class, while plain values still
  split on commas. A literal prefix match always wins first, so a real
  directory such as `app/[slug]` keeps matching by prefix; an unclosed `[` is
  a plain prefix too. Plain and glob values combine as a union, and a
  malformed glob (such as a trailing slash) exits with code 2
  (`invalid --path pattern`). `--path` combines with `--status`, an empty
  `--path=` exits with code 2, and a filtered-out empty `list` prints
  `no comments` without the stored-scopes hint. `list`, `export`,
  `resolve --all` and `reopen --all` also accept repeatable `--author NAME`
  flags (one name per flag, so names containing commas work) that keep only
  comments whose root message author matches NAME (case-insensitive, e.g.
  `--author Claude`); `--author=` or an all-blank value exits with code 2,
  explicit-id `resolve`/`reopen` reject it with code 2, filtered-out empty
  results omit the stored-scopes hint, and it combines with `--status` and
  `--path` (all must match). `list`, `export`, `summary` and `resolve`/
  `reopen --all` also accept repeatable `--text SUBSTR` flags (one whole value
  per flag kept verbatim — commas and leading/trailing spaces are
  significant; multiple include values match with OR) that keep threads
  whose root message or any reply contains SUBSTR (case-insensitive
  substring); a value written `!term` is an exclusion and drops threads whose
  root or any reply contains it (include and exclusion terms combine with
  AND; a value of only `!` characters stays a literal include term, and the same rule
  applies to `delete --all`/`review`/`send`); it combines with the other
  filters (AND), `--text=` or an all-blank value exits with code 2,
  explicit-id `resolve`/`reopen` reject it with code 2, and filtered-out
  empty `list` output omits the stored-scopes hint.
- `--since TIME` and `--until TIME` filter `list`, `export`, `summary`,
  `resolve`/`reopen --all` and `delete --all` to comment threads whose
  creation time falls inside the closed window (either flag optional, AND
  with the other filters). Accepted values: RFC3339 with an offset
  (`2026-12-30T08:00:00Z`), a UTC date `YYYY-MM-DD` (with `--until` the whole
  day is included), a relative age `30m`/`2h`/`7d`/`1w`, or `now`. Explicit
  ids and `delete --seq` reject both flags with exit code 2; empty or
  unparseable values exit 2 naming the accepted formats; a window with
  `--since` after `--until` matches nothing (exit 0, `no comments` / `[]`).
- `export` prints the same compact Markdown the TUI copies with `y` (scope
  header with `list`/`reply`/`resolve` hints, comments grouped by path and
  line, all thread messages); without `--status` it exports the open (not
  outdated) threads like the TUI and resolved threads are skipped in the body.
  `--include-resolved` extends the default (no `--status`) set to open +
  resolved and renders resolved threads in the Markdown body too (the header
  `comments:` count and `--json`/`--out` follow the same set); with `--status`
  it only affects rendering, not the class filter. `--status` selects another
  class; `--status resolved` without `--include-resolved` prints the header
  with no bodies and notes on standard error that resolved threads are skipped
  (the `--json` notice names the `text` field and suggests
  `--include-resolved`). `--exclude-outdated` drops outdated comments from the
  selection in every export form (text, `--json`, `--jsonl`, `--diff`); it
  cannot be combined with `--status outdated` (exit 2; `--status unresolved`
  narrows to open comments) and needs a derived scope like `--status` (an
  explicit `--scope` exits 1). `--out FILE` writes the text to a file atomically
  (creating parent directories) and still prints the confirmation line on
  standard output; `--out -` streams the same text to standard output with no
  confirmation line (handy for `| pbcopy`). Exporting a `--scope` whose outdated state is unknown (a
  scope passed by key rather than derived from the current work tree) warns on
  standard error and skips outdated filtering unless `--status` is given.
  `--include-patch` appends the unified diff hunk around each comment's
  anchor line (new side first, then old; falling back to the file's first up
  to 3 hunks with `... (N more hunks)` when more were omitted) as a fenced
  `diff` block after its messages, truncated to 60 lines with
  `... (truncated)` when cut, and adds a `patch` field to each `--json`
  comment; a comment on a file without a diff in the derived range is
  exported without a block, and an explicit `--scope` warns on stderr that
  the diff context is unavailable and skips the blocks. `--diff` prints the
  raw unified diff of every changed file (path ascending, original hunk
  order) with each selected comment appended right after its anchor line as
  `  >> comment <id> [<status>] <author>: <body>` (multi-line bodies joined
  with ` ↵ `, outdated shown as `open (outdated)` or `resolved (outdated)`, and
  comments whose anchor line is not in any hunk appended after the file diff); the comment set follows
  the same defaults and filters as the Markdown export (`open` only unless
  `--status`/`--include-resolved`, `--path`/`--author`/`--text`/`--since`/
  `--until`); it cannot be combined with `--json`, `--include-patch` or
  `--out` (exit 2) and an explicit `--scope` cannot produce the diff (exit 1).
  `--jsonl` prints the selected comments one compact JSON object per line, in
  the same order and with the same fields as the `comments` array of `--json`
  (including `outdated`/`outdatedUnknown` and `patch` with `--include-patch`);
  an empty selection prints nothing and exits 0. It cannot be combined with
  `--json`, `--diff` or `--out` (exit 2).
- `list --sort KEY` orders the filtered comments by `path` (default:
  path → line → created time → id), `line`, `created`, `updated`,
  `status` (open < outdated < resolved, then path → line → created → id),
  `replies` (thread message count descending, then path order), `author`
  (root author, case-insensitive ascending, blank as `unknown`), `unresolved`
  (open and outdated before resolved, matching the TUI overview's sort),
  `open` (open rows first) or `outdated` (outdated rows first);
  `created`/`updated` sort ascending by time with the path order as
  tie-breaker. `--sort` values are matched case-insensitively after trimming;
  `--sort status`/`open`/`outdated` need a derivable scope so outdated state
  is known (an explicit `--scope` exits 1 like `--status`). `list --reverse` flips the
  final order; text output and the `--json` array always share the same order,
  `--count` ignores sorting, and an unknown `--sort` value prints the accepted
  keys and exits 2. `--limit N` and `--offset N` page the ordered result
  (`--offset` skips the first N entries, `--limit` keeps at most N; both apply
  to text, `--json`, `--jsonl` and `--count`; `--limit` must be a positive
  integer and `--offset` a non-negative integer, other values exit 2). `export` keeps the fixed path-grouped Markdown order.
- `summary --sort KEY` orders the per-path lines by `path` (default),
  `total`, `open`, `resolved`, `outdated` or `unresolved` (that count
  descending; `unresolved` counts open + outdated), `author` (smallest root
  author, blank as `unknown`; with `--by-author` the author name) or
  `updated` (latest update among the comments included by
  `--status`/filters, descending), ties broken by path; `--reverse` flips the
  final order (ties included); `--json`'s `paths` array, `--jsonl` and the
  text lines follow the same order and an unknown value exits 2. `--limit N`
  and `--offset N` page the path lines (with `--by-dir` the directory lines)
  in text, `--json` (`paths`/`dirs`) and `--jsonl` while the `total` counts
  stay full; `--json` echoes `limit`/`offset` when given (including
  `--offset 0`), `--jsonl` lines do not carry them, an out-of-range page
  prints no path rows (the text `scope`/`total` header stays), invalid values
  exit 2. `--by-author` groups the same counts by the root message's author instead
  of the path (empty author is `unknown`; text, `--json` `authors`,
  `--jsonl` one object per author, `paths` stays `[]` and `dirs` is omitted);
  it combines with `--sort`/`--reverse`, `--limit`/`--offset` and the
  filters, while `--by-dir` (exit 2), `--depth` and `--sort updated` are
  rejected. `comment scopes --limit N --offset N` pages the listed scopes after
  `--empty` and `--sort`/`--reverse` (text, `--json` and `--jsonl`), is rejected with
  `--prune` (exit 2), prints `no scopes on this page` / `no empty scopes on
  this page` when an existing list is paged past its end, and invalid values
  exit 2.
- `list --jsonl` prints one compact JSON object per matching comment (same
  fields and `--sort`/`--reverse` order as the `--json` array; nothing when
  no comment matches); `summary --jsonl` prints one compact line per path (or
  one per directory object with `--by-dir`)
  with `path`/`total`/`open`/`resolved`/`outdated` in the same order as
  `summary --json`'s `paths` (with `--by-author` one object per author with
  `author` instead of `path`); `review --jsonl` prints a `{"type":"header",...}`
  line (scope/base/head/compare, `comments{...}`, `marks{...}`), one
  `{"type":"file",...}` line per changed file in the same order as the
  `--json` `files` array, and with `--check` a trailing `{"type":"check",...}`
  line (exit code follows `--check`); `scopes --jsonl` and `show --jsonl` are
  described with those commands, and `export --jsonl` under `export` below.
  `--jsonl` is rejected with exit code 2 when combined with `--json`,
  `--markdown`, (for `list`) `--count`, (for `export`) `--diff`/`--out` or
  (for `scopes`) `--prune`.
- `list --count --json` prints one JSON object `{total, open, resolved,
  outdated, outdatedKnown}` counting the filtered (and paged) entries by
  their exclusive three-type state; `outdated` is 0 and `outdatedKnown` false
  when the scope cannot derive outdated state (any explicit `--scope`, not
  derived from the work tree). `--count --jsonl` stays rejected (exit 2).
- `list --count` prints only the matching comment count (`0 comments`/`1
  comment`/`N comments`) after the same `--status`/`--path`/`--author`/`--text`/`--since`/`--until` filters; with `--json` it prints the state breakdown object above (`--jsonl` stays mutually exclusive, exit code 2) and it never prints the stores-scopes hint. `export --json` prints a structured object with
  `repo`/`scope`/`base`/`head`/`compare`/`comments`/`ids`/`count`/`text`,
  where `comments`/`ids`/`count` are the `--status`/`--path`/`--author`/`--text` filtered set
  (including resolved/outdated entries when that status is asked for) and
  `text` equals the Markdown export (`--out` then writes the JSON text).
- When `list` finds no comments in text mode and the repository has stored
  scopes, it adds a `stored scopes: ... · run diffwalk comment scopes` line
  (up to three keys, then `…`) after `no comments` so the valid `--scope`
  keys are discoverable without leaving the command; `--json` stays `[]`.
- `scopes` lists the comment scopes stored for this repository, newest
  update first by default, so a script can discover valid `--scope` keys;
  `--sort updated|comments|bookmarks|key` orders by latest update (default), comment
  count (descending), bookmark count (descending) or scope key (ascending), with ties broken by key
  ascending, and `--reverse` flips the final order (text, `--json` and
  `--jsonl` follow the sort; scopes --prune rejects --sort/--reverse): text output
  prints one line per scope (key, kind, mode, baseline short hash, comment
  count, `N bookmarks` when the scope has bookmarks, update time) and `--json` outputs `key`/`mode`/`kind`/`base`/
  `comments`/`bookmarks`/`marks`/`updatedAt` fields (`[]` when none, text says
  `no stored scopes`); `--jsonl` prints one compact object per scope in the
  same order and shape (nothing when none; cannot be combined with `--json` or
  `--prune`). `updatedAt` follows comment activity (create, reply,
  resolve, reopen, edit, reattach, delete, mark or baseline changes); like the
  other read commands it changes no comment, scope or mark rows (opening the
  shared database may create and register it on first use). `--empty` narrows
  the list (text, `--json` or `--jsonl`) to scopes with no comments and no
  bookmarks (text says `no empty scopes` when there are none); `--prune` uses
  the same rule, so a scope holding only bookmarks is never listed or pruned
  (passing its key to `--prune` is refused with the content summary). `--match QUERY` keeps only scopes
  whose key, kind or mode contains every space-separated term
  (case-insensitive; a term written `!term` excludes scopes whose key, kind
  or mode contains it, and a term of only `!` characters stays a literal
  term); it combines
  with `--empty`, `--sort`, `--reverse`,
  paging and `--json`/`--jsonl`, and with `--prune` limits the candidates to
  the matching scopes (named keys outside the match count as not found).
  `--prune --as NAME` deletes empty
  scopes together with their marks (only the scope keys passed as arguments,
  or every empty scope when none are given); `--dry-run` prints
  `<key> would be pruned by <as>` without touching the database, a named key
  that still has comments rejects the whole batch with exit code 2, text
  prints `<key> pruned by <as>` per removed scope (or `no empty scopes`) and `--json`
  outputs `action`/`scope`/`scopes`/`count` (plus `dryRun` under
  `--dry-run`).
- `summary` prints the scope's overall counts with the same three-type
  definition (`total` = open + resolved + outdated); `--by-dir [--depth N]`
  aggregates the rows by directory with the same key rule as `stats --by-dir`
  (root files under `.`, default depth 1), printing one directory line per
  group and adding `byDir`/`depth`/`dirs` to `--json` (`paths` becomes `[]`),
  with `--depth` rejected without `--by-dir` and `--sort updated` rejected
  with `--by-dir`; one line per path in
  sorted order (`path  total N · open X · resolved Y · outdated Z`); `--json`
  outputs `repo`/`scope`/`base`/`head`/`compare`/`outdatedKnown`/`counts`/
  `paths` (empty `paths` is `[]`). When outdated state is unknown (an explicit
  `--scope` not derived from the work tree) outdated counts as 0, the text
  says `outdated unknown`, and `outdatedKnown` is false. `summary` accepts
  the same `--status`/`--path`/`--author`/`--text`/`--since`/`--until` filters as `list` (repeatable and
  comma rules identical; all must match; empty values and an unknown
  `--status` exit 2, `--status` needs a known outdated state or exits 1) and
  counts only the matching comments; without filters it counts the whole
  scope. `--stale` counts only outdated comments: counts and rows mirror
  `--status outdated` (open/resolved always 0, total = outdated), combinable
  with `--by-dir [--depth N]`, filters, sorting (except `--sort author`) and
  paging; text adds a `stale: <N> outdated` line after `total:`, `--json`
  adds `"stale": true`, and `--stale` is rejected with `--by-author` (exit 2)
  and exits 1 with a `--stale cannot tell outdated state` hint when outdated
  state is unknown (an explicit `--scope` not derived from the work tree). It
  modifies nothing.
- `review` prints a read-only combined panel of the range derived from the
  work tree, for scripts that want comment and review-mark state in one call:
  four scope header lines (`scope   : <key> (<mr|range>)`, `base    : <label>`,
  `head    : <label>`, `compare : <two-dot|three-dot>`), the comment summary
  `comments: <total> (open O, resolved R, outdated X)`, the mark summary
  `marks   : <files> files · <reviewed> reviewed · <unreviewed> unreviewed · <low> low`,
  the bookmark summary `bookmarks: <total> (<files> files, <stale> stale)`,
  the recorded review baseline line `baseline: <short>` (the first 8
  characters of the scope's stored baseline commit, or `baseline: (none)`
  when the scope has no stored baseline yet), then one row per changed file in path order:
  `<reviewed|unreviewed>  <status>  <path>  comments: O open, R resolved, X outdated  bookmarks: N`
  (low-attention files append `  low`); an empty change list prints `no files`
  after the headers. `--json` outputs `scope`/`base`/`head`/`compare`/
  optional `baseline` (omitted when no baseline is recorded)/`comments{total,open,resolved,outdated}`/`marks{files,reviewed,unreviewed,lowAttention}`/`bookmarks{total,files,stale}`/
  `files[{path,status,reviewed,lowAttention,comments{open,resolved,outdated},bookmarks}]`;
  the `--jsonl` header carries the same optional `baseline` field.
  The same `--status`/`--path`/`--author`/`--text`/`--since`/`--until` filters
  as `list` narrow the comment counts only; file rows and mark counts always
  cover every changed file. `--scope` is rejected (exit 2) because `review`
  derives the comparison from the work tree; the store is opened read-only,
  so a missing database means zero comments and zero marks and is never
  created. `--markdown` prints a Markdown review report instead (mutually
  exclusive with `--json`, exit 2): a `# Review: <repo> — <scope> (<mr|range>)`
  title, a header list (`- base`, `- head`, `- compare`, `- baseline:
  \`<short>\`` or `- baseline: (none)`, `- marks: R/N
  reviewed (P%)`, `- comments: T (open O, resolved R, outdated X)`,
  `- bookmarks: T (M files, K stale)`), a
  `## Files` checklist (`- [x] \`path\` (+A -D)` with `(low)` and non-`M`
  status markers, a ` — O open, R resolved, X outdated` tail when the file
  has filtered comments and a ` — N bookmarks` tail when it has bookmarks;
  `no files` when the range is empty) and a
  `## Comments` section (`### \`path:line\` — <open|resolved|outdated>`,
  author, quoted root body and `- reply by <author>: <body>` lines; omitted
  when no filtered comment matches). `--markdown --out FILE` writes the report
  atomically (creating parent directories) and prints `exported review to
  <path>`; `--out -` streams the report to standard output instead, keeping
  the `--check` exit code; `--out` without `--markdown` exits 2. `--check` turns the command
  into a CI-style completion gate: it exits 0 only when every changed file is
  reviewed and no open or outdated comment remains after the filters
  (including threads on files that left the change list; a resolved outdated
  thread still counts until deleted or reattached, and stale bookmarks of the
  scope — path left the change set or anchor left the file's diff, the same
  rule as `diffwalk bookmark checks` — count as pending), else exit 1; the text output appends `check   : ok` or `check   : pending (N
  unreviewed, M open, K outdated[, S stale bookmarks])` after the file rows, `--json` adds
  `"check": {ok, unreviewed, open, outdated, staleBookmarks}`, and `--markdown` keeps its
  report unchanged while following the same exit code (with `--out` the file
  is still written when the gate fails). Without `--check`
  nothing changes. `review` also reports the scope's bookmarks: text output
  adds a `bookmarks: N (M files, K stale)` summary line and `bookmarks: N` on
  each file row; `--json` and the `--jsonl` header carry
  `"bookmarks": {total, files, stale}` and each file entry its `bookmarks`
  count (in `--jsonl` the header line's `bookmarks` is the summary object
  while each file line's `bookmarks` is the integer count); bookmarks on files
  hidden by `--ignore-whitespace` still count in `total` and as stale for the
  gate; `--markdown` adds the summary line and a `N bookmarks` suffix on
  files with bookmarks. `--sort path|size|added|deleted|status|low|reviewed|unreviewed|comments|open|outdated|unresolved|bookmarks`
  and `--reverse` order the file rows (`open`/`outdated`/`unresolved` sort by
  the file's open, outdated or open+outdated comment count descending,
  `bookmarks` by bookmark count descending) (text, `--json`/`--jsonl` `files` and the
  Markdown `## Files` checklist; the `## Comments` section keeps its path/line
  order). `--limit N` (positive integer) and `--offset N` (non-negative
  integer) page the sorted file rows (text, `--json`/`--jsonl` `files` and
  the Markdown `## Files` checklist; `## Comments`, the `marks`/`comments`
  counts and the `--check` gate stay full); `--json` and the `--jsonl`
  header add `limit`/`offset` when given; an out-of-range page prints no
  file rows, invalid values exit 2. `--ignore-whitespace` / `--no-ignore-whitespace`
  (mutually exclusive, exit 2) hide files whose changes are whitespace-only
  (`git -w`) or force the full change set, overriding the `DIFFWALK_WHITESPACE`
  default: file rows, `marks`/`comments` counts, sorting, paging and the
  Markdown `## Files` checklist and `## Comments` section follow the visible
  files, while outdated state stays derived from the full change set (a hidden
  whitespace-only file's comments never flip to outdated) and `--check` still
  counts unresolved open/outdated comments on hidden files as pending; `--json`
  and the `--jsonl` header add `ignoreWhitespace: true` when active.
- `list`, `show` and `summary` without `--scope` derive the current MR or range
  from the work tree exactly like the TUI; `--scope` selects another stored scope key.
  `show` reports the comment's scope and its derived outdated state when the
  comment belongs to the evaluated scope and outdated state is known for it
  (`outdatedUnknown` in JSON whenever outdated cannot be derived — another
  scope, an explicit `--scope` without work-tree derivation, or a comment
  missing from the scope snapshot); `list` and `show` never modify the database. `show` takes one or
  more ids (space or comma separated, duplicates dropped in order): one id
  prints the same text block or JSON object as before, several ids print one
  block per id in input order separated by a blank line (JSON becomes an array
  in the same order); `--jsonl` prints one compact JSON object per id in input
  order (a single id is still one line, not a wrapped object) and cannot be
  combined with `--json` (exit 2); a missing id fails with code 1 naming it and prints no
  partial output, and no id is a usage error (code 2).
- Errors (unknown id, missing `--as`, empty message, comment in another
  repository) exit non-zero with a readable message. An explicitly empty
  value-flag argument (`--scope=`, `--base=`, `--head=`, `--compare=`,
  `--out=`, `--as=`, or the same with a blank string) is a usage error: the
  command exits 2 with `flag --<name> needs a value` instead of falling back
  to its default (`--message=` keeps the command's own empty-message error).
- The TUI rereads the current scope from the database before every comment
  write and on `r` reload, so CLI replies and resolves show up and are never
  overwritten by the TUI's in-memory snapshot.
- Read-only subcommands (`list`, `export`, `summary`, `show`, `scopes`
  without `--prune`) and all `--dry-run` previews (`resolve`/`reopen`/`delete`
  including `--all`, `add`/`move`/`reply`/`edit` including `--stdin`,
  `scopes --prune`, `send`) open the store read-only: when
  `$DIFFWALK_HOME/diffwalk.db` does not exist yet they treat it as empty and
  never create the directory or database file, a checkpointed database leaves
  no `-wal`/`-shm` sidecar files, and a corrupt or unreadable store exits 1 instead of
  reporting empty data; write commands create it on first use.

## Sending comments to a running Claude Code session

Pressing `Y` on the diff or tree page opens the Claude session picker. It lists
only Claude Code sessions that are **already running** on this machine, read
from Claude Code's session registry (`$CLAUDE_CONFIG_DIR/sessions`, default
`~/.claude/sessions`). Each row shows the session name (or the first eight
characters of its ID), status and working directory; sessions whose working
directory matches the current repository are listed first, then by most recent
activity. Press `/` to filter the list by name, working directory (typed raw or as the
displayed `~` path) or session ID (case-insensitive; space-separated terms
must all match, each hitting any of those fields; matched characters in the
name and displayed path are shown in bold accent colour,
`Enter` keeps the filter, `Esc` clears it);
`↑`/`↓`, `g`/`G`, the row count and the send target all follow the filtered
list, the title shows `N of M` sessions and the footer badge `filter <query>`.
`Esc`/`q` clears a kept filter first, then closes the picker; `r` rescans and
re-applies the filter. A filter with no match shows `no sessions match
"<query>"` and sends nothing. Sessions from the spare pool, dead processes,
and records whose messaging socket no longer exists are ignored. A session with no published
auth key is shown with `(not sendable)` so it is clear why it cannot be used.

Confirming a session sends the same Markdown export used by `y`:

1. The export is written to `.git/diffwalk/comments.md` (kept even if the send
   fails).
2. diffwalk connects to the session's local Unix-domain messaging socket and
   writes two newline-delimited JSON frames — `{"type":"auth","token":...}`
   followed by `{"type":"user","message":{"role":"user","content":...}}` — with
   a 2-second timeout.
3. The picker closes and the footer reports whether the send succeeded, failed
   (with the reason), or that the session is no longer running.

diffwalk **never starts, resumes or forks a Claude process** — it has no
`--resume`/`--continue`/`-p` path. If no session is running, the picker shows
`no running Claude sessions` and nothing is sent; `y` still exports to the
clipboard and the copy file.

This delivery uses Claude Code's local cross-session messaging protocol
(observed in 2.1.348: the registry files under `sessions/`, the
`messagingSocketPath` field, the `<pid>.<sha256(socketPath)>.key` token file and
the auth/user frame format). It is an internal interface and may change in
future Claude Code releases; when the registry or fields are absent the picker
simply lists no sessions or reports a readable error, and commenting plus `y`
export are unaffected.

## Claude Code plugin: toggle diffwalk beside a session

The `claude-plugin/` directory packages diffwalk as a Claude Code plugin that
opens or closes diffwalk in a split pane beside the current session, rooted at
the workspace repository.

Claude Code has no first-party API for embedding an arbitrary TUI in the
session sidebar. Desktop panes, mods and agent-team split views only render
Claude Code's own components or teammates. The practical path is a plugin
command that shells out to the terminal's split-pane CLI, which is what this
plugin does. The slash command runs the bundled script through dynamic shell
execution (`!` + `allowed-tools: Bash(bash *)`), so the model does not need a
turn to start the pane.

**Load it for one session without installing:**

```bash
claude --plugin-dir /path/to/diffwalk/claude-plugin
```

**Or install from GitHub (or a local clone) through the marketplace at the
repository root:**

```bash
claude plugin marketplace add lonsty/diffwalk
claude plugin install diffwalk@diffwalk
```

For a local clone, pass the clone's root path to `marketplace add` instead of
`lonsty/diffwalk`. The marketplace manifest is `.claude-plugin/marketplace.json`
at the repository root and points at `./claude-plugin`.

To pick up a newer plugin version after an update:

```bash
claude plugin marketplace update diffwalk
claude plugin update diffwalk@diffwalk
```

then run `/reload-plugins` (or restart the session). `claude --plugin-dir`
reads the working copy directly, so it needs no update step.

Then run `/diffwalk:toggle` inside a Claude Code session. The script picks the
directory in this order: `git rev-parse --show-toplevel` from the current
directory, `$CLAUDE_PROJECT_DIR`, then `$PWD` (diffwalk opens its repository
picker outside a git repository). The command takes no user arguments and does
not splice them into a shell command; to target another repository, start the
session there or set `CLAUDE_PROJECT_DIR`.

The script chooses the first detected split-pane backend, without starting
any server or terminal:

| Backend | Detection | Split |
|---|---|---|
| tmux | `$TMUX`, or a background session while tmux has an attached client | `split-window -h -d` on the current window or the focused attached client's session |
| zellij | `$ZELLIJ` | `new-pane -d right --no-focus --close-on-exit -- diffwalk` |
| wezterm | `$WEZTERM_PANE` | `split-pane --right --percent N -- ...` (nothing is started without `WEZTERM_PANE`) |
| kitty | `$KITTY_LISTEN_ON` and `allow_remote_control` (`kitten @ ls` works) | `launch --location=vsplit --keep-focus -- diffwalk` |

Every backend keeps focus in the Claude Code pane and opens the new pane on
the right. `DIFFWALK_PANE_SIZE` overrides the default `50%` split size.
Background/daemon Claude Code sessions (including the `bg-pty-host` sessions
used for background jobs) do not inherit the user's terminal environment, so
`TMUX` can be empty even though tmux is running; the script then targets the
focused attached tmux client's session (or the first attached client).

Re-running `/diffwalk:toggle` in the same directory closes the existing
plugin diffwalk pane (tmux tags panes with `@diffwalk_dir`; zellij and wezterm
match the pane cwd/command; kitty matches cwd and title) and reports `closed
diffwalk pane`. Only plugin-tagged panes are closed. When no backend is available,
or `diffwalk` is missing, the command prints a copyable
`cd '<dir>' && diffwalk` / install hint and exits successfully; an explicit
directory argument that does not exist exits nonzero.

## Low-attention files

Lock files, generated code and test files are hidden by default and shown
dimmed with `a`. They are called **low-attention files** rather than
"generated": `*_test.go` is not generated, it is simply low-signal for the main
review.

The rules follow `.gitignore` and live in a global config file:

```
$XDG_CONFIG_HOME/diffwalk/ignore   (fallback: ~/.config/diffwalk/ignore)
```

- Without the file, built-in defaults apply (the same list as before:
  lock files, `.sum`, `.lock`, `_test.go`, `.pb.go`, `.gen.go`, `.min.js`,
  `.min.css`).
- When the file exists, its rules **replace** the built-in defaults.
- Syntax: one pattern per line; `#` comments; `!` negation; a trailing `/`
  matches directories and everything under them; a pattern containing `/` is
  anchored to the repository root; a pattern without `/` matches at any depth;
  `*`, `?`, `**` wildcards; the last matching rule wins.
- Press `I` twice on the tree page to generate a commented copy of the default
  rules at that path for editing (the status bar asks for confirmation first).
  It never overwrites an existing file.
- If the file exists but cannot be read, the page shows `ignore config: ...`
  and falls back to the built-in defaults.
- A `.diffwalkignore` file at the repository root is layered on top of the
  global/default rules: its rules are appended after them, so `!pattern` can
  clear a built-in or global rule (and new patterns add repo-specific ones).
  It is read-only per repository and can be committed with the project; a
  missing file adds nothing, an unreadable one is reported like the global
  config. Every command that lists changes (`mark`, `comment review`,
  `stats`, `--debug-diff`, `doctor`, the TUI) uses the same merged rules.

## Mark CLI

`diffwalk mark` reads and updates review marks (the "reviewed" state shown in
the file tree) outside the TUI:

Every `diffwalk mark` subcommand accepts `-h` / `--help` (and `-?`) and prints its
own USAGE, OPTIONS and NOTES with exit 0; `diffwalk help mark <sub>` prints the
same text.

```bash
diffwalk mark list [--json|--jsonl|--count [--json]] [--reviewed|--unreviewed] [--low-attention] [--path PATTERN]... [--sort path|size|added|deleted|status|low|reviewed|unreviewed] [--reverse] [--limit N] [--offset N] [--ignore-whitespace|--no-ignore-whitespace] [--base REF] [--head REF] [--compare MODE]
diffwalk mark list --stale [--json|--jsonl] [--base REF] [--head REF] [--compare MODE]
diffwalk mark list --scope KEY [--json|--jsonl]
diffwalk mark add [PATH...] [--all] [--path PATTERN]... [--stdin] [--null] [--dry-run] [--json] [--base REF] [--head REF] [--compare MODE]
diffwalk mark remove [PATH...] [--all] [--path PATTERN]... [--stdin] [--null] [--dry-run] [--json] [--base REF] [--head REF] [--compare MODE]
diffwalk mark clear [--dry-run] [--json] [--base REF] [--head REF] [--compare MODE]
diffwalk mark prune [--dry-run] [--json] [--base REF] [--head REF] [--compare MODE]
```

- The comparison is derived from the work tree the same way the TUI and the
  comment CLI do (ignoring low-attention rules, resolving the baseline the
  same way), and marks are stored with the same two-sided content
  fingerprints the TUI uses: a mark stops applying when the file changes.
  `--scope` is rejected (exit 2) because these commands need the current
  change list and fingerprints.
- `list`, `--dry-run` and empty writes open the store read-only: they never
  create the data directory or database file and write nothing (a missing
  database means no marks).
- `list --stale` shows the stored marks of the current scope that no longer
  verify (fingerprint changed or the path left the change list): text rows
  `<path>  stale` in path order (`no files` when none), `--json` outputs
  `{scope,base,head,compare,total,stale:true,paths}`. `list --scope KEY` lists
  every stored mark of an explicit scope key as `<path>  stored` (path order,
  `no files` when none) without deriving the comparison or verifying
  fingerprints; `--json` outputs `{scope,stored:true,total,paths}`. Both
  options are mutually exclusive with `--reviewed`/`--unreviewed`/
  `--low-attention` and with each other (exit 2); `--scope` also rejects
  `--base`/`--head`/`--compare` (exit 2); `--sort`/`--reverse` are rejected
  with `--stale` and `--scope` (exit 2). `--sort path|size|added|deleted|status|low|reviewed|unreviewed`
  orders the file rows (default path; size/added/deleted descending, status
  letter ascending, low/reviewed/unreviewed put matching files first, ties by
  path; `comments`, `open`, `outdated` and `unresolved` are only supported by
  `comment review` and rejected here)
  and `--reverse` flips the final order;
  the order applies to the text rows and the `--json` `files` array.
  `--path PATTERN` (repeatable, the same gitignore-style glob as
  `mark add --path`: `*`/`?`/`[...]` within one path segment, `**` across
  segments, case-sensitive; each flag is one whole pattern, no comma split;
  several patterns form a union) keeps only matching changed files, combined
  with `--reviewed`/`--unreviewed`/`--low-attention`, counting (`--count`
  reports the filtered, pre-paging totals) and the flags below; an invalid
  glob or missing value exits 2, `--path` is rejected with `--stale`/`--scope`
  (exit 2), and when nothing matches the output is `no files` (exit 0).
  `--limit N` (positive integer) and `--offset N` (non-negative integer) page
  the filtered, sorted file rows (text, `--json` `files`, `--jsonl`; `total`
  and the reviewed/unreviewed/lowAttention counts stay the full filtered totals, `--json`
  adds `limit`/`offset` when given (an explicit `--offset 0` is echoed), an
  out-of-range page prints `files: []`,
  nothing in `--jsonl`, or `no files`), and are rejected with `--stale` and
  `--scope` (exit 2); invalid values exit 2. `--ignore-whitespace` /
  `--no-ignore-whitespace` (mutually exclusive, exit 2) hide files whose
  changes are whitespace-only (`git -w`) or force the full change set on the
  plain list, overriding the `DIFFWALK_WHITESPACE` default; both flags are
  rejected with `--stale` and `--scope` (exit 2), `--json` adds
  `ignoreWhitespace: true` only when the view is active, and `add`/`remove`/
  `clear`/`prune` never take the flags or follow the environment (they always
  use the full change set). `add`/`remove`/`clear`/`prune` still
  reject `--scope`.
- `list` prints every changed file of the range: text rows are
  `<reviewed|unreviewed>  <status>  <path>  +A -D` (low-attention files append
  `  low`); `--reviewed` and `--unreviewed` narrow the rows (mutually
  exclusive), `--low-attention` keeps only low-attention files, and no rows
  prints `no files`. `--json` outputs `scope`/`base`/`head`/`compare`/
  optional `baseline` (the scope's recorded baseline commit, first 8
  characters, omitted when none is recorded; same value as `comment review
  --json`)/`total`/`reviewed`/`unreviewed`/`lowAttention`/`files` where `total`
  counts the listed rows and the reviewed/unreviewed/lowAttention counts cover
  the listed view's changed files (whitespace-only files hidden by the view are
  excluded). `--count` prints `<N> files` and with `--json`
  `{total,reviewed,unreviewed,lowAttention}` counted over the filtered rows
  before paging; it cannot be combined with `--jsonl`, `--stale` or `--scope`
  (exit 2).
  `--jsonl` prints one compact object per listed file row (`path`, `status`,
  `added`, `deleted`, `lowAttention`, `reviewed`) in the same order (filters and `--sort`/`--reverse` apply; no rows print
  nothing); with `--stale` it prints `{"path":...,"stale":true}` per path and
  with `--scope` `{"path":...,"stored":true}` per path. `--jsonl` cannot be
  combined with `--json` (exit 2).
- `add` marks the named changed files reviewed (with their current
  fingerprints), `remove` unmarks them and `clear` drops every stored mark of
  the scope (including stale marks of files no longer in the change list);
  `--all` applies add/remove to all changed files. `--path PATTERN`
  (repeatable) selects changed files matching a glob (`*`/`?`/`[...]` within
  one path segment, `**` across segments, case-sensitive); it is mutually
  exclusive with explicit path arguments and `--all` (exit 2), combines with
  `--stdin` as a union, prints `no files match PATTERN` (exit 0) when nothing
  matches (`--json` prints `count: 0` with empty `paths`). `--stdin` appends paths
  read from standard input (newline-separated, trimmed; a line starting with
  `{` is parsed as a JSONL object and its `path` field is taken, with the
  other `mark list --jsonl` fields `status`/`added`/`deleted`/`lowAttention`/
  `reviewed`/`stale`/`stored` accepted (any JSON type) and ignored so
  `mark list [--stale|--scope KEY] --jsonl | diffwalk mark add --stdin` works; unknown fields, duplicate keys, trailing content or an empty
  `path` exit 2 naming the line; with `--null`
  NUL-separated and verbatim, for `git diff -z --name-only | diffwalk mark add
  --stdin --null`); `--null` requires `--stdin`, cannot combine with `--json`
  and NUL-terminates the text rows; `--all` is mutually exclusive with paths
  and `--stdin`. Paths are resolved against the working directory (like git
  and `ignore check`) and must be changed files of the current comparison
  (exit 2 naming the offender otherwise).
  `prune` drops only the scope's stale marks (the same set as
  `list --stale`: fingerprint changed or path left the change list) and keeps
  still-valid marks; text rows are `<path>  pruned` (`<path>  would be pruned`
  with `--dry-run`), no stale marks print `no files`, `--json` outputs
  `{action:"pruned", scope, paths, count}` (plus `dryRun: true` when
  previewing), and with `--dry-run` or no stale marks the database is never
  created or written.
  Other files' marks are left untouched. Text rows are `<path> reviewed` /
  `<path> unreviewed` (dry-run: `would be reviewed` / `would be unmarked`);
  `--json` outputs `action` (`marked`/`unmarked`)/`scope`/`paths`/`count`
  (plus `dryRun: true` under `--dry-run`); `--dry-run` writes nothing; a
  failed store write exits 1 without printing success rows.

## Bookmark CLI

`diffwalk bookmark` reads and updates diff page bookmarks (the `B` key in the
TUI) outside the TUI:

```bash
diffwalk bookmark list                         # bookmarks of the current range
diffwalk bookmark add a.txt:42                 # bookmark a new-side line
diffwalk bookmark checks --json                # ok / stale-file / stale-line
diffwalk bookmark prune --dry-run              # preview stale bookmarks to drop
```

Every `diffwalk bookmark` subcommand accepts `-h` / `--help` (and `-?`) and
prints its own USAGE, OPTIONS and NOTES with exit 0; `diffwalk help bookmark
<sub>` prints the same text.

```bash
diffwalk bookmark list [--json|--jsonl] [--scope KEY] [--path PATTERN]... [--side new|old] [--sort path|line] [--reverse] [--base REF] [--head REF] [--compare MODE]
diffwalk bookmark add (PATH:LINE | --path PATH (--new N | --old M) | --stdin) [--dry-run] [--json] [--base REF] [--head REF] [--compare MODE]
diffwalk bookmark remove (PATH:LINE | --path PATH (--new N | --old M) | --stdin) [--dry-run] [--json] [--base REF] [--head REF] [--compare MODE]
diffwalk bookmark clear [--dry-run] [--json] [--base REF] [--head REF] [--compare MODE]
diffwalk bookmark checks [--json|--jsonl] [--path PATTERN]... [--scope KEY] [--sort path|line] [--reverse] [--base REF] [--head REF] [--compare MODE]
diffwalk bookmark prune [--dry-run] [--json] [--base REF] [--head REF] [--compare MODE]
```

- Bookmarks are stored per repository and review scope in the same global
  SQLite database as marks and comments, keyed by repo-relative path and line
  anchor (`n:<new>` new side, `o:<old>` deletions). The comparison is derived
  from the work tree like the mark and comment CLIs (`DIFFWALK_BASE` and
  `DIFFWALK_COMPARE` provide defaults). `--scope` is accepted by `list` and
  `checks`; `add`/`remove`/`clear`/`prune` reject it with exit 2.
- `list` prints `<path>:<line>  new N` (or `old M`) rows in path order;
  `--sort line` orders by line first, `--reverse` flips either order;
  `--path PATTERN` (repeatable, the same gitignore-style glob as `mark`
  `--path`, union) keeps matching paths, and `--side new|old` keeps only
  new-side or old-side anchors before sorting. No bookmarks prints `no bookmarks`.
  `--json` outputs `{scope,base,head,compare,bookmarks:[{path,old,new,line,anchorKey}]}`;
  `--jsonl` prints one bookmark object per line. `--scope KEY` lists an
  explicit stored scope without deriving the comparison (`--json` carries
  `stored:true` and omits base/head/compare).
- `add`/`remove` take a new-side `PATH:LINE` or `--path PATH` with
  `--new N` / `--old M` (mutually exclusive, positive integers) and are
  idempotent (`changed:false` when the bookmark already has the requested
  state). Text output is `bookmarked <path>:<line>` / `unbookmarked
  <path>:<line>` (dry-run: `would be bookmarked` / `would be unbookmarked`);
  `--json` outputs `{action,scope,path,old,new,anchorKey,changed}` plus
  `dryRun:true` under `--dry-run`.
- `clear` removes every bookmark of the current derived scope: text prints
  one `<path>:<line>  cleared` row per bookmark (`no bookmarks` when none,
  dry-run rows read `would be cleared`); `--json` outputs
  `{action:"cleared",scope,paths,count}` plus `dryRun:true` under
  `--dry-run`.
- `add`/`remove --stdin` read JSONL records from standard input instead of a
  single target: each line has `path` (optionally with a `:LINE` suffix)
  plus `new`/`old` (positive integers) or `anchorKey` (`n:N`/`o:N`); the
  extra fields of `list --jsonl` / `checks --jsonl` are ignored so those
  streams pipe straight in. Every line is parsed and validated before anything
  runs (malformed JSON, unknown fields, non-positive lines, missing fields exit
  2 and write nothing). Valid records whose anchor is not in the derived diff
  are reported as failed results (error text on stderr, not written) while the
  rest proceed; the command exits 1 when any failed and 0 otherwise. `--json`
  prints `{action,scope,results:[{path,old,new,line,anchorKey,changed,error?}],
  changed,unchanged,failed,dryRun?}`; text prints one outcome line per record.
  `--stdin` cannot be combined with `PATH:LINE` or `--path/`--new/`--old`
  (exit 2), and `--dry-run` stays read-only.
- `checks` lists every bookmark of the derived scope (or an explicit
  `--scope KEY`) with its status: `ok` (path in the change set and anchor in
  its diff), `stale-file` (path not in the change set) or `stale-line`
  (anchor not in the file's diff); explicit `--scope` skips the diff check and
  reports `stored`. Text rows are `<status>  <path>:<line>  new N|old M`, no
  bookmarks prints `no bookmarks`, `--json` prints
  `{scope,base,head,compare,stale,bookmarks:[{path,old,new,line,anchorKey,
  status,reason}]}` (`stale` counts non-ok entries), `--jsonl` prints one
  entry per line; `--path`, `--sort` and `--reverse` apply as in `list`.
  `checks` is read-only, never creates the database, and exits 0 when it only
  finds stale entries; `--scope` and `--base/`--head/`--compare` are
  mutually exclusive (exit 2).
- `prune` removes the current derived scope's stale bookmarks (same rule as
  `checks`): text rows are `<path>:<line>  new N|old M  pruned` (dry-run:
  `would be pruned`), no stale bookmarks prints `no stale bookmarks`,
  `--json` prints `{action:"pruned",scope,paths,count,stale}` (`dryRun: true`
  when previewing); `--scope` is rejected (exit 2) and `--dry-run` or an empty
  stale set never creates the database.
- Read-only commands (`list`, `checks`, every `--dry-run`) and a `clear` or
  `prune` with nothing to remove open the store read-only and never create the
  database; usage errors exit 2 and repository/scope errors exit 1.

## Doctor

`diffwalk doctor [--json|--jsonl]` checks the runtime environment read-only, in a fixed
order, one line per check (`<name>  <status>  <detail>`, status `ok`/`warn`/
`fail`):

- `version` — the diffwalk version;
- `git` — `git --version` (missing or failing is `fail`: diffwalk needs git);
- `delta` — `delta --version` (missing is `warn`: raw unified diff fallback);
- `repo` — whether the current directory is inside a git work tree and the
  checked-out branch (outside is `warn`: the TUI opens the repository picker);
- `ignore` — the ignore config path (`$XDG_CONFIG_HOME/diffwalk/ignore`):
  defaults when absent, `ok` with the path when readable, `fail` when present
  but unreadable, `warn` when the path cannot be resolved at all;
- `store` — `$DIFFWALK_HOME/diffwalk.db`: `ok` "not created yet" when absent;
  opened read-only and checked with SQLite `quick_check` when present (`fail`
  when corrupt, unreadable or a directory); a healthy database also reports
  `tables: N/N` and an older one missing schema tables is `warn` with
  `missing: bookmarks, ...`;
- `bookmarks` — the current repository's bookmarks, read-only: `ok` `not
  created yet` when the database is absent, `ok` `no repository` outside a
  git work tree, `ok` `no bookmarks` when none are stored, otherwise `ok`
  `<rows> bookmarks in <scopes> scope(s)` (singular `scope` when one; an
  old database without the `bookmarks` table is `warn` `missing bookmarks
  table`);
- `claude` — the Claude sessions directory used by `comment sessions`/`send`
  (`warn` when missing);
- `env` — any non-empty `DIFFWALK_*` overrides (including the plugin's
  `DIFFWALK_PANE_SIZE`/`DIFFWALK_PLUGIN_NEW`, plus `NO_COLOR`) in effect;
- `config` — the global config file (`$XDG_CONFIG_HOME/diffwalk/config`):
  `ok` `absent (<path>)` when missing, `ok` with the path and the settings
  that override defaults as `key=value (file)` / `key=value (env)` (env wins,
  invalid env values are ignored like `config show`, `NO_COLOR` reports
  `theme=mono (env)`; `; defaults` when none override), `warn`
  `config invalid: ...` when it does not parse, `warn` when the path cannot be
  resolved;
- `history` — `$DIFFWALK_HOME/history.json` (query input history): `ok`
  `absent (<path>)` when missing, `ok` with `<K> inputs, <N> entries` when
  readable (only the UI's known input kinds and non-blank entries count), `warn` `unsupported history version N (not overwritten)` for a
  newer schema, `fail` when the JSON is corrupt.

Exit code 0 when nothing failed, 1 when any check is `fail`, 2 on usage errors.
`--json` prints `{"checks":[{name,status,detail}],"ok":bool}` in the same order;
`--jsonl` prints one compact `{name,status,detail}` object per check (no outer
`ok`, same exit code) and cannot be combined with `--json` (exit 2).
`doctor` never creates the database or any directory and never runs a writing
git command.

## Stats

`diffwalk stats [--json|--jsonl] [--by-dir [--depth N]|--by-status|--by-file] [--path PATTERN]... [--sort path|files|added|deleted|low|avg|attention|status|bookmarks] [--reverse] [--limit N] [--offset N] [--ignore-whitespace|--no-ignore-whitespace] [--base REF] [--head REF] [--compare MODE]`
prints a read-only size summary of the current change set, derived from the
work tree with the same comparison and ignore rules as the TUI and the
mark/comment CLIs:

```
files     : 4 (1 low-attention)
added     : +5
deleted   : -1
attention : 3 files  (+4 -1)
low       : 1 file  (+1 -0)
bookmarks : 3 (2 files)      # only when the scope has bookmarks
```

Bookmarks of the current scope are read through a read-only store (a missing
database means none and is never created): `--json` always carries
`bookmarks{total,files}` (files counts listed files with at least one
bookmark), each `--by-dir`/`--by-status`/`--by-file` row and `--jsonl` line
carries a `bookmarks` count, and text output adds the `bookmarks` summary
line and table column only when the scope has bookmarks (otherwise the old
text output is unchanged).

`--by-dir` appends a table grouped by the first path segment of each changed
file (root files under `.`). `--depth N` groups by the first N path segments
instead (directories joined with `/`, e.g. `internal/ui`; a file with fewer
segments uses its parent; `--depth` without `--by-dir` or a non-positive /
non-integer value exits 2). Rows are ordered by directory name by default;
`--sort files|added|deleted|low|avg|attention|bookmarks` orders by that count
descending (ties by name; `bookmarks` sorts by the scope's bookmark count
and needs a `--by-*` table; `low` is the low-attention file count, `avg` the
average changed lines per file `(added+deleted)/files` compared exactly by
cross-multiplication, `attention` the non-low-attention file count) and
`--reverse` flips the final order (the same order applies to the text table,
the `--json` `dirs` array and `--jsonl`; an unknown `--sort` value exits 2
listing the accepted keys). `--by-dir --jsonl` prints one compact directory
object (`dir`/`files`/`added`/`deleted`/`lowAttention`) per line in the
sorted, paged order (no lines when there are no directories); `--jsonl`
without a grouping flag or combined with `--json` exits 2. `--limit N` and `--offset N`
page the sorted table rows (text and the `--json` `dirs`/`statuses`/`fileRows` array) while the
`files`/`added`/`deleted`/`attention`/`low` summary stays full; `--json`
echoes `limit`/`offset` when given (including `--offset 0`), an
out-of-range page keeps only the table header, invalid values exit 2, and
both flags require `--by-dir`, `--by-status` or `--by-file` (exit 2 without one):

```
dir    files  added  deleted    low
.          2     +3     -1      0
pkg        1     +1     -0      1
sub        1     +1     -0      0
```

`--path PATTERN` (repeatable) keeps only changed files matching the gitignore-style
glob (the same semantics as `mark add --path`: `*`/`?`/`[...]` within one path
segment, `**` across segments, case-sensitive; each flag is one whole pattern
and is not split on commas, so `--path '[a,b].txt'` works; several patterns
form a union). The summary, split, `--by-dir`/`--by-status` tables, sorting,
paging and `--json`/`--jsonl` all follow the filtered files; an invalid glob or
a missing value exits 2, and when nothing matches the text output is `no files`
(exit 0) with zero counts in JSON.

`--by-status` appends a table grouped by each file's status letter (`A`/`M`/
`D`/`R`/`?`, the same letters the file list shows; copies and typechanges are
reported as A/M by the parser) with the same columns, ordering keys, reverse,
paging and JSONL rules as `--by-dir`; default order follows the file list's
status order A, D, M, R, then `?`. `--by-file` appends one row per changed
file (`path` left-aligned, `status`, `added`, `deleted`, `low`); `--by-dir`,
`--by-status` and `--by-file` are mutually exclusive (exit 2), `--sort status`
sorts by the status letter (only with `--by-status` or `--by-file`; ties by
name/path) and `--by-file --jsonl` emits one compact
`path`/`status`/`added`/`deleted`/`lowAttention` object per line (same field
names as `mark list --jsonl`). `--by-status --jsonl` emits one compact
`status`/`files`/`added`/`deleted`/`lowAttention` object per line:

```
status  files  added  deleted    low
A           1     +2     -0      0
D           1     +0     -2      0
M           2     +3     -1      1
```

`--json` prints one object with the same numbers (display labels `base` and
`head`, resolvable commit revs `baseRev`/`headRev` — `headRev` is empty for
the working tree — `compare`, `files{total,lowAttention}`, `added`, `deleted`,
`attention{files,added,deleted}`, `low{files,added,deleted}`); the `dirs` array
is included only with `--by-dir`, `byStatus: true` plus the `statuses` array
only with `--by-status`, and `byFile: true` plus the `fileRows` array only
with `--by-file`. With no changed files the text output is
`no files` (exit 0) and the JSON counts are zero. Binary and untracked files
count as files with zero added/deleted lines. In a repository with no
main/master or remote branch the base falls back to `HEAD` (HEAD versus the
working tree, like the TUI). `--by-dir` column widths are measured in terminal
cells, so wide (CJK) directory names stay aligned. `stats` never opens or
creates the database and does not compute content fingerprints; `--scope`,
unknown flags and positional arguments exit 2. `--ignore-whitespace` hides
files whose changes are whitespace-only (`git diff -w`, like the TUI's `w`
view) and `--no-ignore-whitespace` forces the full change set; the two flags
are mutually exclusive (exit 2) and either overrides the `DIFFWALK_WHITESPACE`
default (`ignore`/`1`/`true`, case-insensitive). The summary, `--by-dir` /
`--by-status` tables, sorting, paging and `--json`/`--jsonl` all follow the
filtered files; `--json` adds `ignoreWhitespace: true` only when the view is
active.

## Config CLI

`diffwalk config` manages the global configuration file
`$XDG_CONFIG_HOME/diffwalk/config` (or `~/.config/diffwalk/config`):

Every `diffwalk config` subcommand accepts `-h` / `--help` (and `-?`) and
prints its own USAGE, OPTIONS and NOTES with exit 0; `diffwalk help config
<sub>` prints the same text.

```bash
diffwalk config path [--json|--jsonl]   # path and whether it exists
diffwalk config show [--json|--jsonl]   # effective settings and their source
diffwalk config init                    # write the commented template (no overwrite)
diffwalk config set [--dry-run] [--json|--jsonl] KEY VALUE
diffwalk config unset [--dry-run] [--json|--jsonl] KEY [KEY...]
```

- `path` prints `path:` and `exists:` lines (`--json`:
  `{"path","exists"}`; `--jsonl`: one compact line); it exits 1 when neither
  `XDG_CONFIG_HOME` nor `HOME` resolves a path.
- `show` prints the six settings `base`, `compare`, `layout`, `theme`,
  `icons` and `whitespace` as `key: value (source)` where the source is
  `env`, `config` or `default` (`icons` and `whitespace` are shown as
  `on`/`off`; an unset `base` shows as `(auto)`). `--json` prints
  `{"path","exists","settings":{key:{"value","source"}}}`; `--jsonl` prints
  one `{"key","value","source"}` object per setting in the fixed order
  above. Priority matches the TUI: non-empty environment variables override
  the config file, which overrides the built-in defaults. A malformed or
  unreadable config file exits 1 naming the error instead of falling back to
  defaults.
- `init` writes the commented template, creating the config directory as
  needed, and never overwrites an existing file (exit 1 when one is there).
- `set KEY VALUE` validates the key (`base`, `compare`, `layout`, `theme`,
  `icons`, `whitespace`) and the value with the file parser's rules
  (normalized to lowercase, e.g. `TRUE` is written as `true`), replaces the
  key's line in place or appends it when absent, and keeps every comment and
  other key. A missing config file starts from the default template. Writes
  are atomic (temp file + rename). `--dry-run` prints `would set KEY = VALUE`
  without writing; `--json` outputs `{path,key,value,changed}` (plus
  `dryRun: true` when previewing). Unknown keys and invalid values exit 2
  and leave the file untouched; a malformed existing file exits 1 and is
  never rewritten.
- `unset KEY [KEY...]` removes the listed keys' assignment lines, keeping
  comments and other keys; a key that is not set is a no-op and unsetting a
  missing file does not create it. Unknown keys exit 2 before writing.
  `--dry-run` prints `would unset KEY` per removed key; `--json` outputs
  `{path,keys,removed,changed}` (plus `dryRun: true` when previewing).
- `--jsonl` with `--json`, unknown flags and unexpected arguments exit 2.
  `path` and `show` are read-only and never create the database or any
  directory.

## Shell completion

`diffwalk completion <bash|zsh|fish>` prints a static completion script built
from the same subcommand/flag table as the CLIs:

```bash
eval "$(diffwalk completion bash)"                    # current bash session
diffwalk completion zsh > "${fpath[1]}/_diffwalk"     # zsh
diffwalk completion fish > ~/.config/fish/completions/diffwalk.fish
```

It completes the top-level options and subcommands (`comment`, `ignore`,
`mark`, `bookmark`, `completion`, `doctor`, `stats`, `config`), each subcommand's sub-subcommands and flags, and the
fixed values of value-taking options (`--compare`, `--status`, `--sort`,
`--source`) at every level where they apply: after such an option only its
values are offered, and after a free-form value option (`--path`, `--base`,
`--limit`, ...) no flag words are offered. The zsh
script registers itself with `compdef`, so `eval "$(diffwalk completion zsh)"`
works as well as dropping it on `fpath`. The command is read-only and never touches a
repository or the database; `completion help` prints usage (exit 0) and an
unknown shell exits 2.

## Ignore CLI

`diffwalk ignore` exposes the low-attention rule engine and the
`$XDG_CONFIG_HOME/diffwalk/ignore` (plus the repository `.diffwalkignore`)
config files without starting the TUI:

Every `diffwalk ignore` subcommand accepts `-h` / `--help` (and `-?`) and
prints its own USAGE, OPTIONS and NOTES with exit 0; `diffwalk help ignore
<sub>` prints the same text.

```bash
diffwalk ignore check [PATH...] [--stdin] [--null] [--json|--jsonl] [--quiet]  # is a path low-attention, and why
diffwalk ignore rules [--json|--jsonl|--count [--json]] [--source default|global|repo]...  # list the active rules with line numbers
diffwalk ignore path [--json|--jsonl]           # print the config path and whether it exists
diffwalk ignore init [--repo]           # write the commented default rules (or repo .diffwalkignore)
```

- `check` resolves each path (relative to the current directory or the
  repository root, or absolute inside the repository), reports the deciding
  rule line: text prints `<path>  low-attention  line N: <pattern>` (or
  `not low-attention` when a `!` rule excluded it) or `<path>  normal`;
  `--json` prints an array of `{path, lowAttention, matched, line, pattern,
  source}`. `--stdin` appends paths read from standard input (one per line,
  or NUL-separated with `--null`, after any positional paths); `--jsonl`
  prints one JSON object per path; `--null` switches both the `--stdin`
  separator and the text/`--jsonl` record terminator to NUL (paths are kept
  verbatim); `--quiet` prints nothing and uses
  only the exit code. `--quiet` cannot be combined with `--json`/`--jsonl`/
  `--null`, and `--json` cannot be combined with `--jsonl`/`--null` (exit 2).
  Exit code 0 means at least one path is low-attention, 1 means none are, and
  2 is a usage, path or config read error (for example a path outside the
  repository or an unreadable config file).
- `rules` prints the active rules (`source: default` or `file`, `path:` then
  `<line>: <pattern>` lines; local rules append `  [repo]`); `--json` outputs
  `source`/`path`/`exists`/`rules` with `line`/`pattern`/`negate`/`dirOnly`/
  `anchored`/`source` per rule. Inside a repository it also reports the
  repository-local file (`repo:` / `repo exists:` lines, JSON `repoPath`/
  `repoExists`/`repoRules`); outside a repository those fields are omitted.
  `--jsonl` prints one compact rule object per active rule (`rules` order;
  empty output when no rules) and cannot be combined with `--json` (exit 2).
  `--source default|global|repo` (repeatable, comma-separated) keeps only
  rules from those sources (text, `--json` `rules`, `--jsonl`; the `--json`
  metadata fields stay complete); an unknown source exits 2. `--count` prints
  `<N> rules` (`1 rule` for one) and with `--json`
  `{total,negated,default,global,repo}` counted over the `--source`-filtered
  set; `--count` cannot be combined with `--jsonl` (exit 2).
- `path` prints `path`, `exists` and `source` (text or `--json`), plus the
  repository-local file lines when inside a repository; `--jsonl` prints the
  same object as one compact line and cannot be combined with `--json`
  (exit 2).
- `check` reports the deciding rule's source (`default`, `file` or `repo`)
  in `--json`/`--jsonl`; a repository-local rule that overrides a global or
  built-in one reports `repo`.
- `init` writes the commented default rules to the global config file; it
  never overwrites an existing file and exits 1 naming it instead.
  `init --repo` writes a commented `.diffwalkignore` template (examples only,
  no active rules) to the current repository root, never overwrites an
  existing file, and exits 2 when run outside a repository.
- `rules` lists the rules from a single `LoadIgnoreLayers` read of the global
  and repository layers, and reports `repo exists` from that same result;
  `check` evaluates through the same layered loader.

## Design

### One frame for every page

There are six pages — tree, diff, ref picker, help, repository picker and the
Claude session picker — and all of them are built by the same `scaffold()`:
title bar, rule, body, rule, footer. The body is forced to exactly
`bodyHeight()` lines, so the lower rule and footer land on the same screen row
on every page. Switching pages never makes the frame jump.

Only the body differs between pages. The title bar starts with the page
context rather than the app name; single-repository pages carry the two ref
chips (each with its `b`/`h` shortcut keycap) on the right, while the
repository picker shows the scan root there instead. The footer is a
btop-style keycap bar with the primary keys for the current page; the full
keymap is on `?`.

### Empty states share one hierarchy

Every page's empty state — no changes, no files match, no comments, no
running Claude sessions, no repositories found, help search with no match and
the diff failure block — uses the same three-line hierarchy: a bold headline
in the accent colour (the error colour for a failed diff load), a dim line
explaining why the page is empty, and a faint action row whose keycaps are
bold body text (`u show all files`, `W show them`, `r retry`, `f switch whole
file`, `esc clear filter`). The block stays centred in its region, keeps its
three rows, and each line is clipped to the terminal width so narrow
terminals never overflow; with `NO_COLOR` the colours drop while the bold
headline and bold action keycaps remain.

### Status is letters, icons are file types

Change status is `A` / `M` / `D` / `R` / `?`. Untracked files get their own
status `?` (shown in the tree row and the diff header, with a dedicated theme
colour that is neither `Added` nor the accent colour) so they are never
confused with a tracked added file `A`; they only appear when the head is
the working tree. A letter is unambiguous at a glance, while a pencil glyph
has to be learned. Icons are used for what the path is: file
types in the change tree, folders and a repository icon in the repository
picker. With `DIFFWALK_ICONS=0` directories fall back to `▸` / `▾`, file rows
lose their glyph, and repository rows keep the same column width without any
Nerd Font glyph; nothing else changes.

### Colours live in one place

Themes are `Theme` values in `style.go`. No render function names a colour
directly, so `DIFFWALK_THEME=light` is a complete alternative rather than a set
of edits spread across the code. The default `auto` follows the terminal's
default background (OSC 11, falling back to `COLORFGBG` and then dark; inside
tmux/screen the query is skipped, so set `DIFFWALK_THEME=light` explicitly on
a light terminal there). The chosen theme is also passed to delta as
`--dark`/`--light`.

### Non-ASCII paths

Git is invoked with `core.quotepath=false` for each child process, so CJK and
other non-ASCII paths appear as themselves instead of as `go\351\241\271....md`.
This does not touch your git config; it is set in the environment of the git
processes diffwalk starts.

### Performance

The renderer only matters if it keeps up with key repeat. Getting there took
four separate fixes, each found by measuring bytes written per keystroke rather
than by guessing:

- **Key repeat was being dropped.** Bubbletea coalesces rapid repeats into one
  message carrying several runes (`"jjj"`), which matched no key case and was
  silently discarded. Such messages are now split and replayed.
- **Rows were not width-stable.** Unselected rows ended at their last glyph
  while the selected row was padded to the full width. When the cursor moved,
  the row it left changed shape, which invalidated the renderer's line-by-line
  frame diff and forced a full repaint of the viewport. Every row now renders to
  the same width whether selected or not; this was the largest win.
- **Width was measured repeatedly.** Each right-aligned column called
  `ansi.StringWidth`, a full grapheme-cluster pass over the accumulated line.
  Width is now accumulated incrementally while the row is built.
- **A scrollbar would rewrite every row.** A bar whose glyph depends on the
  scroll position changes on every row during a scroll, which defeats line
  reuse, so the visible row range goes in the footer instead.

Diff rendering runs asynchronously in a `tea.Cmd`, so switching files never
blocks input. On a 300-file change set, a keystroke writes roughly 730 bytes
instead of 12.6 KB, and mean scroll latency is about 5 ms rather than 400 ms.
These numbers come from the frame-byte measurements described above, not from a
standing benchmark; `BenchmarkTreeView` covers the render path itself.

The ref picker's commit list is loaded asynchronously too, with a per-branch
cache, so fast movement across branches never runs `git log` on the input path.
Batched key-repeat messages replay the state update directly and sync the
viewport once at the end, keeping bursts linear. Screen-row-to-list-index
mapping for mouse clicks lives in one shared viewport helper used by every
list page, so rendering and click handling cannot disagree after scrolling.

Hover motion is delivered by `WithMouseAllMotion()` (click and wheel still work
where the terminal falls back to cell-motion reporting). Every row keeps the
same width whether selected, hovered or plain, so moving the highlight does not
force a full repaint. Mouse-wheel handling in the ref picker dispatches by the
pointer's column, never by the keyboard focus column.

## Limitations

- **No jumping to a symbol** — line numbers work (`:` on the diff page),
  but this is a reviewer, not an editor.
- Comments can be marked resolved or deleted locally, and resolved and
  outdated comments are skipped by export/send, but they are not synced to a
  remote service.
- Sending to Claude Code depends on its local cross-session messaging socket
  and session registry (see above); it never launches a new session.
- Binary files are marked `bin` and the diff page shows git's own message.
- Requires `delta` for a readable diff; without it the raw unified diff is shown.

Review marks and comments persist in `~/.diffwalk/diffwalk.db` (SQLite,
`$DIFFWALK_HOME` overrides the directory), keyed by the repository's git
common dir and the review (MR) identity or comparison range and mode, with the
recorded baseline commit per entry. The old `.git/diffwalk/state.json` file is
no longer read or written, and no data is migrated from it. Review marks are guarded by each file's fingerprint
on both ends, so editing a file invalidates its mark; comments are kept when a
file changes and are not silently deleted. Renames are detected and shown as
`R`.

## Development

```bash
go build -o "$(go env GOPATH)/bin/diffwalk" ./cmd/diffwalk  # build
go test ./...                                   # unit tests
go test -bench . -benchtime 300x                # render benchmarks
go vet ./... && gofmt -l .                      # what CI checks
claude plugin validate --strict claude-plugin   # Claude Code plugin manifest
```

The code is organised as `cmd/diffwalk` (process entry and the `comment`
CLI), `internal/git` (git command access), `internal/diff` (changed-file
model, tree and ignore rules), `internal/comment` (comment-thread domain
model), `internal/store` (global SQLite persistence), `internal/claude`
(running Claude Code session discovery and local socket delivery) and
`internal/ui` (bubbletea model, pages and rendering). The `claude-plugin/`
directory holds the Claude Code plugin (command, script, manifest and icon);
`internal/plugin` tests the plugin script and layout.

`dev_preview.go` renders one screen offscreen, without a terminal. It sits
behind the `preview` build tag, so it is not in the shipped binary.

`go run` uses the current directory for both the module and the repository, so
to preview another repository build the tag once and run the binary from there:

```bash
go build -tags preview -o /tmp/dwprev .

# inside any repository
cd /path/to/repo
/tmp/dwprev 110 30                      # tree
/tmp/dwprev 110 30 down enter           # move to row 2 and open it
/tmp/dwprev 110 30 t / f e a            # open the picker and search "fea"
/tmp/dwprev 110 30 c                    # switch compare mode
/tmp/dwprev 110 30 dclick:6,4           # double-click the 4th row
/tmp/dwprev 110 30 hover:5,5            # hover the 2nd body row
/tmp/dwprev 110 30 down enter i hi shift+enter there enter   # comment on a line
```

| Argument | Meaning |
|---|---|
| `<w> <h>` | terminal size in cells (default `100 30`) |
| `click:X,Y`, `dclick:X,Y` | click at a 1-based screen cell |
| `hover:X,Y` | hover (motion event) at a 1-based screen cell |
| `wheelup:Y`, `wheeldown:Y` | wheel at a row |
| anything else | sent as a key; `enter`, `esc`, `tab`, `space`, `backspace`, `up`, `down`, `left`, `right`, `home`, `end`, `pgup`, `pgdown`, `shift+up`, `shift+down`, `shift+tab`, `shift+enter`, `alt+enter` and `ctrl+a`..`ctrl+z` are named, everything else is literal |

| Variable | Meaning |
|---|---|
| `DW_RAW=1` | escape ANSI sequences so the output is readable |
| `DW_BASE` | base ref to preview (default: the same auto-detection as the real run) |

## License

MIT — see [LICENSE](LICENSE).
