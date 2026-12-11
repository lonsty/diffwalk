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

Nerd Font optional. Without one, `DIFF_TUI_ICONS=0` falls back to plain arrows.

## Usage

```bash
cd core
diff-tui                 # auto-pick the source ref
diff-tui origin/master   # explicit source ref
```

## Screens

Two full pages rather than one split view — **the tree and the diff each get the whole
terminal**, which removes all the alignment and width-squeezing problems of a split.

### Tree page

```
 diff-tui   15 files · 6 reviewed                    origin/master → working tree
──────────────────────────────────────────────────────────────────────────────────
 cmd/                                                                        1/1
 └─  M main.go                                                           +24 -20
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
| `Space` | Mark reviewed and jump to the next file |
| `x` | Toggle reviewed |
| `Tab` | Fold the current directory |
| `Shift+↓` / `Shift+↑` | Expand all / collapse all |
| `a` | Show generated files |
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
| `Space` / `Ctrl+D` / `PgDn` | Scroll half a page |
| `n` / `N` | Next / previous file |
| `f` | Whole file vs changed hunks |
| `x` | Toggle reviewed |
| `Esc` / `h` / `←` | Back to the tree |

**Mouse**

- Click a row to select it; click it again (double click) to open the diff or fold
  the directory.
- Wheel scrolls the tree and the diff.
- Click the underlined `‹source›` / `‹target›` chips in the header to pick that ref.
- In the ref picker: wheel moves, clicking the selected row commits it.

Mouse mode is enabled at startup. Hold your terminal's bypass modifier (usually
`Shift`) to select text normally.

Opening a diff marks the file reviewed.

## Choosing refs

`b`-style nested menus are gone. `s` and `t` each open one flat list:

```
 diff-tui ›  choose target                                            ‹main› → ‹feat@ba28e5d›
 tree  working tree                                                            feat@ba28e5d
 *br   feat                                                              ba28e5d  39 minutes ago
  br   main                                                              8d78654  71 minutes ago
  cmt  ba28e5d  300 files                                                39 minutes ago
  cmt  48fa440  mid                                                      50 minutes ago
```

- **Working tree** appears only for the target: diffing *to* uncommitted state is
  meaningful, diffing *from* it is not. It shows the branch and HEAD commit it applies to.
- Branches show their tip hash; commits show their own hash and subject.
- Typing filters by prefix (`backspace` edits the filter).
- The default view is unchanged: the target is the working tree, i.e. uncommitted
  changes against the source.

The header always shows both ends as clickable chips, so the current comparison is
never a guess.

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
