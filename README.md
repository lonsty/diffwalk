# diff-tui

A terminal change reviewer. **Tree-based file navigation + full-page diffs**, built for
reviewing what an agent changed.

## Why

`gdv` dumps every file at once; `gdf` makes you pick from a numbered list. Both miss
three things:

1. **Tree structure** — when changes are spread across directories, a flat list hides the shape
2. **Review state** — get interrupted halfway and you have no idea where you stopped
3. **Noise suppression** — `go.sum` and `*_test.go` drown out the real changes

diff-tui adds those three.

## Install

```bash
cd ~/workspace/git/mine/diff-tui
go build -o ~/.local/bin/diff-tui .
```

Requires `git` and `delta` (delta renders the diff; without it you get raw unified diff).

Nerd Font optional. Without one, `DIFF_TUI_ICONS=0` falls back to plain text.
Theme: `DIFF_TUI_THEME=light` for a light background (default is `dark`).

## Usage

```bash
cd core
diff-tui                 # auto-pick the source ref
diff-tui origin/master   # explicit source ref
```

## Screens

Four pages, all built by the same `scaffold()`: **title bar, rule, body, rule,
footer**. The body is clamped to exactly `bodyHeight()` lines, so the lower rule
and footer sit at the same screen row on every page — switching pages never jumps.

| Page | Title bar |
|---|---|
| tree | `diff-tui › tree › 15 files · 6 reviewed` |
| diff | `diff-tui › diff › M path/to/file › changed hunks` |
| refs | `diff-tui › refs › source ref` |
| help | `diff-tui › help` |

Every page carries the same ref chips on the right, so the current comparison is
visible no matter where you are.

### Tree page

```
 diff-tui › tree › 15 files · 6 reviewed  ‹origin/master@f381757› → ‹feat@9ed9dc8›
──────────────────────────────────────────────────────────────────────────────────
 scheduler/
 ├─  cmd/                                                                    1/1
 │  └─  M main.go                                                         +24 -20
 internal/                                                                   1/8
 ├─  logic/                                                                  1/7
 │  ├─  converter/                                                           0/1
 │  │  └─  D batch_renew.go                                                      D
 │  ├─  M batch_field_mapper.go                                            +5 -5
 │  ├─  M keyword.go                                                      +76 -1
 │  └─  A renewal_scan.go                                                  +261
 └─  repo/                                                                   2/3
    ├─  M rpc/keyword.go                                                 +36 -27
    └─  A db/renewal.go                                                   +391
```

- **Directory names** in bold blue, with `reviewed/total` on the right: untouched directories
  show just the total, partially reviewed show `2/5` in cyan, fully reviewed show `5/5`
  and dim out along with their files
- **Status letters**: `A` green (added) · `M` yellow (modified) · `D` red (deleted)
- **Reviewed files dim to grey** — state is carried by colour only, with no marker character,
  so nothing shifts out of alignment
- **Grey files**: generated files (hidden by default)

### Diff page

```
 diff-tui › M internal/logic/batch_field_mapper.go  [changed hunks]             +5 -5
──────────────────────────────────────────────────────────────────────────────────
  1 ⋮  1 │package logic
  2 ⋮    │// old comment
    ⋮  2 │// new comment
...
──────────────────────────────────────────────────────────────────────────────────
 ↑↓ scroll  n/N file  f whole file/hunks  x reviewed  ← back          61/188
```

Above 150 columns delta switches to a side-by-side layout. File and hunk headers are
omitted — the title bar already has the path.

Press `f` to switch between **changed hunks only** (3 lines of context) and the
**whole file** (IDE-style full context). Useful when you need to see how an edit sits
in its surroundings.

## Keys

The layout follows the review loop: open a file, mark it, move on.

**Tree**

| Key | Action |
|---|---|
| `↑` `↓` / `k` `j` | Move |
| `Enter` / `l` / `→` | Open diff / expand directory |
| `h` / `←` | Collapse directory / go to parent |
| `Space` | Toggle reviewed (on a directory: fold it) |
| `Tab` | Fold / unfold the current directory |
| `Shift+↓` / `Shift+↑` | Expand all / collapse all |
| `a` | Include generated files |
| `s` | Choose the source ref |
| `t` | Choose the target ref |
| `r` | Reload the change list |
| `g` / `G` | First / last row |
| `?` | Help |
| `q` | Quit |

**Diff**

| Key | Action |
|---|---|
| `↑` `↓` / `k` `j` | Scroll one line |
| `Space` / `Ctrl+D` / `PgDn` | Scroll half a page down |
| `Ctrl+U` / `PgUp` | Scroll half a page up |
| `g` / `G` | Top / bottom |
| `n` / `N` | Next / previous file |
| `f` | Whole file vs changed hunks |
| `Esc` / `h` / `←` | Back to the tree |

**Mouse**

- Click a row to select it; click it again to open the diff or fold the directory.
- Wheel scrolls the tree and the diff.
- Click a header chip to pick that ref. The chips are on every page, so this
  works from the tree, the diff, the ref picker and the help screen.
- In the ref picker, clicking a branch loads its commits; double-clicking a
  commit picks it. `s` / `t` inside the picker jump to the other side.
- Hold your terminal's bypass modifier (usually `Shift`) to select text normally.

`?` opens this keymap on every page; it scrolls with the usual keys when the
terminal is too short to show all of it, and `esc` closes it.

An empty pane always says why: `no changes` when nothing differs, `only generated
files changed (N hidden)` when the filter is what hides the list (press `a`), and
`git failed: …` when the change list could not be read. An empty file's diff page
says `no changes in this file` rather than showing nothing.

Opening a diff marks the file reviewed.

## Choosing refs

`s` and `t` open the source and target pickers. Both are two columns: branches on
the left, the selected branch's commits on the right.

```
 diff-tui › refs › target ref              ‹origin/master@f381757› → ‹feature/x@9ed9dc8›
 branches                              │ commits  in feature/x
  working tree                         │ 9ed9dc8  alice  3 days ago   fix renewal fallback
  master                               │ 25ca29b  bob    8 days ago   upgrade core
 *feature/x                            │ 098b5bc  bob    8 days ago   resend alert
  origin/feature/y                     │ 651911a  bob    8 days ago   emergency keywords
```

Remote prefixes are drawn italic and faint, so `origin/x` reads as a remote
branch rather than a local one with an odd name. Remote branches are listed even
when a local branch shares the short name: `master` and `origin/master` are
different intentions. Commits show hash, author, time
and subject in aligned columns.

- Each side remembers its **branch and commit together**, so a commit reachable
  from several branches reopens on the branch you chose it from, with the cursor
  sitting on that commit.
- The picker opens on that branch, or with the focus already in the commit
  column on that commit when the side is a specific commit.
- `↑↓` moves within a column, `tab` / `←` / `→` switch columns.
- `/` starts a **fuzzy** search of the branch column: `rtw` matches
  `origin/feature/retro_review-workflow`. Matches are ranked by how early and
  how tightly the characters line up. While searching, printable characters go
  into the query instead of triggering shortcuts, so a branch containing `s`
  or `t` can be typed; only control keys still act. Typing outside search mode
  is ignored, so a terminal that sends raw escape bytes as keystrokes cannot
  corrupt the list.
- `enter` on a branch moves focus to its commits; `enter` on a commit picks it.
- The value the current side actually points at is marked `*` in a fixed
  two-column gutter, in whichever column it lives: the branch, the commit, or
  the **working tree** row. A side that names only a branch points at that
  branch's tip, so the top commit row is the marked one. The checked-out branch
  is marked `●` instead, so the two facts never share a glyph.
- The target's default, **working tree**, is the first row of the *commit* column,
  not a branch: it is a state, not a ref. Picking it returns the target to the
  default (uncommitted changes on HEAD).

The header shows both ends as chips. Every chip shows `name@commit` — branches
and commits are directly comparable, and the name and hash are coloured
separately. Clicking a chip opens that side's picker, and the chip being edited
is boxed while the picker is open.

## Look and feel

All three pages — tree, diff, ref picker — share one frame: a title bar, a rule,
the body, a rule, and a footer. `scaffold()` builds it, so the chrome cannot
drift page to page; only the body differs, and only the title bar changes its
right-hand side (the ref chips).

Change status is shown with `A` / `M` / `D` letters rather than icons: the
letter is unambiguous at a glance, whereas a pencil glyph is not. Icons are used
only for file types, where the glyph carries information the filename does not.

Colours come from a `Theme` value in `style.go`: `DIFF_TUI_THEME=light` selects
the light variant. Nothing in the render code names a colour directly.

## Generated-file rules

Hidden by default; `a` shows them, dimmed:

| Rule | Examples |
|---|---|
| Exact name | `go.sum`, `package-lock.json`, `yarn.lock`, `uv.lock`, `Cargo.lock` |
| Suffix | `.sum`, `.lock`, `_test.go`, `.pb.go`, `.gen.go`, `.min.js`, `.min.css` |

Edit `noisySuffixes` / `noisyNames` in `main.go`.

## Ref resolution

The default source follows the same chain as `gd`: command-line argument →
`origin/main` → `origin/master` → `origin/HEAD` → upstream branch → local `main`/`master`
→ root commit. Works in repositories with no remote. The target defaults to the working
tree.

Both ends diff against their fork point (`merge-base`), not the branch tip, so a source
branch that has gained commits upstream does not pollute the view.

## Running from a subdirectory

All git calls are executed at the repository root and paths are repo-relative, so
launching from `internal/logic` works the same as from the top level.

## Where it fits

| Command | Shape | Use |
|---|---|---|
| `gda` | Multi-repo overview | Which repo has activity |
| `gd --stat` | File list | A quick scan |
| `gdv` | Everything, paged | Read it all, few files |
| **`diff-tui`** | **Tree + review state + noise filtering** | **Review file by file, many changes** |

## Performance notes

Lag had several distinct causes, found by measuring bytes written per keystroke rather
than guessing:

- **Key repeat was dropped.** Bubbletea coalesces repeats into one multi-rune message
  (`"jjj"`), which matched no key case and was silently discarded. Such messages are now
  split and replayed.
- **Repeated width measurement.** Each row measured itself with `ansi.StringWidth`, a
  full grapheme-cluster pass over the accumulated line, once per right-aligned column.
  Width is now accumulated incrementally while the row is built.
- **Rows were not width-stable.** Unselected rows stopped at their last glyph while the
  selected row was padded to the terminal width. When the cursor moved, the row it left
  changed shape, which invalidated the renderer's line-by-line frame diff and forced a
  full repaint of the viewport on every keystroke. Every row now renders to the same
  width, selected or not — this was the dominant cost.
- **No scrollbar column.** A bar whose glyph depends on scroll position changes every
  row during a scroll, which again defeats line reuse. The viewport range is shown in
  the footer instead.

Diff loading is asynchronous, so switching files never blocks input.

Measured on a 300-file change set: keystrokes write ~730 bytes instead of ~12.6 KB while
scrolling, and mean scroll latency dropped from ~400 ms to ~5 ms.

## Text encoding

Git is invoked with `core.quotepath=false`, so CJK and other non-ASCII paths
appear as themselves rather than as `rules/go\351\241\271....md`.

## Known limitations

- **Review state does not persist** across runs
- **No binary handling** — marked `bin`, git's message shown on the diff page
- **No in-app search** in the diff pane
- Requires Go 1.27+ to build; the binary is ~5 MB

## Development

```bash
go build -o ~/.local/bin/diff-tui .          # release build
go run -tags preview . 110 30 down enter     # render one screen offscreen
go run -tags preview . 110 30 down enter esc # ...then back on the tree page
go test -bench . -benchtime 300x             # render benchmarks
```

`dev_preview.go` only compiles under the `preview` tag, so it is not in the shipped
binary. `DT_RAW=1` escapes ANSI sequences for inspection.

## Possible next steps

- Persist review state to `.git/diff-tui-reviewed`
- Search inside the diff pane
- Sort by change size
- Pair `*_test.go` with the source file it covers
