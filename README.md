# diff-tui

A terminal change reviewer. **Tree-based file navigation + full-page diffs**, built for
reviewing what an agent changed.

## Why

`gdv` dumps every file at once; `gdf` makes you pick from a numbered list. Both miss
three things:

1. **Tree structure** — when changes are spread across directories, a flat list hides the shape
2. **Seen state** — get interrupted halfway and you have no idea where you stopped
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
diff-tui                 # pick a base automatically
diff-tui origin/master   # explicit base
```

## Screens

Two full pages rather than one split view — **the tree and the diff each get the whole
terminal**, which removes all the alignment and width-squeezing problems of a split.

### Tree page

```
 diff-tui   15 files · 6 seen                                   base origin/master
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

- **Directory names** in bold blue, with `seen/total` on the right: untouched directories
  show just the total, partially reviewed show `2/5` in cyan, fully reviewed show `5/5`
  and dim out along with their files
- **Status letters**: `A` green (added) · `M` yellow (modified) · `D` red (deleted)
- **Seen files dim to grey** — state is carried by colour only, with no marker character,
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
 ↑↓ scroll  f whole file/hunks  n/N file  l/H pan  u unseen  ← back        61/188
```

Above 150 columns delta switches to a side-by-side layout. File and hunk headers are
omitted — the title bar already has the path.

Press `f` to switch between **changed hunks only** (3 lines of context) and the
**whole file** (IDE-style full context). Useful when you need to see how an edit sits
in its surroundings.

## Keys

**Tree page**

| Key | Action |
|---|---|
| `↑` `↓` / `k` `j` | Move |
| `→` / `l` / `Enter` | Expand directory / open diff |
| `←` / `h` | Collapse directory / jump to parent |
| `Tab` | Toggle the current directory |
| `Shift+↓` / `Shift+↑` | Expand all / collapse all |
| `Space` | Directory: fold; file: toggle seen |
| `s` | Mark seen, go to next file |
| `a` | Show/hide generated files |
| `b` | Choose a base branch and commit |
| `g` / `G` | First / last row |
| `Esc` / `q` | Quit |

**Diff page**

| Key | Action |
|---|---|
| `↑` `↓` / `k` `j` | Scroll one line |
| `Space` / `Ctrl+D` / `PgDn` | Scroll half a page |
| `f` | Toggle whole file / changed hunks |
| `n` / `N` | Next / previous file (without returning to the tree) |
| `l` / `H` | Pan right 4 columns / back 8 (for long lines) |
| `s` | Mark seen and go to next file |
| `u` | Mark unseen |
| `Esc` / `q` / `←` | Back to tree |

Opening a diff marks the file seen.

**Base picker**

| Key | Action |
|---|---|
| `b` | Open the picker (branch list, newest first) |
| `Enter` | On a branch: show its commits. On a commit: use it as the base |
| `Esc` | Back one stage, then out |

The first row of the commit list is always **use tip of `<branch>`**, so you can select a
branch without pinning a commit.

## Generated-file rules

Hidden by default; `a` shows them, dimmed:

| Rule | Examples |
|---|---|
| Exact name | `go.sum`, `package-lock.json`, `yarn.lock`, `uv.lock`, `Cargo.lock` |
| Suffix | `.sum`, `.lock`, `_test.go`, `.pb.go`, `.gen.go`, `.min.js`, `.min.css` |

Edit `noisySuffixes` / `noisyNames` in `main.go`.

## Base resolution

Same as `gd`: command-line argument → `origin/main` → `origin/master` → `origin/HEAD` →
upstream branch → local `main`/`master` → root commit. Works in repositories with no
remote.

## Where it fits

| Command | Shape | Use |
|---|---|---|
| `gda` | Multi-repo overview | Which repo has activity |
| `gd --stat` | File list | A quick scan |
| `gdv` | Everything, paged | Read it all, few files |
| **`diff-tui`** | **Tree + seen state + noise filtering** | **Review file by file, many changes** |

## Performance notes

Fast key repeat used to feel laggy. Two causes, both fixed:

- Bubbletea coalesces key repeats into one multi-rune message (`"jjj"`), which matched no
  key case and was silently dropped. Such messages are now split and replayed.
- Rendering measured each row's width repeatedly with `ansi.StringWidth`, which runs a
  grapheme-cluster pass over the whole accumulated line. Width is now accumulated
  incrementally as the row is built.

Diff loading is asynchronous, so switching files never blocks input.

## Known limitations

- **Seen state does not persist** across runs
- **No binary handling** — marked `bin`, git's message shown on the diff page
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

- Persist seen state to `.git/diff-tui-seen`
- Search inside the diff pane
- Sort by change size
- Pair `*_test.go` with the source file it covers
