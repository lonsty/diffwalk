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
already read, and generated files drown out the real changes.

diffwalk adds three things:

1. **A tree.** Changes grouped by directory, with per-directory counters, so the
   scope of the change set is visible before you read a single line.
2. **Review state.** A file is marked as soon as you open it, and `Space` marks
   or unmarks it directly. The tree dims what is done and shows `2/5` on
   directories in progress. Marks persist under `.git/diffwalk/state.json`: if
   you step away mid-review, the tree still shows where you stopped.
3. **Noise suppression.** Lock files, generated code and `*_test.go` are hidden
   by default and can be shown with one key.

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

All configuration is by environment variable.

| Variable | Values | Default | Meaning |
|---|---|---|---|
| `DIFFWALK_BASE` | any ref | auto-detected | initial source ref |
| `DIFFWALK_THEME` | `dark`, `light` | `dark` | colour theme |
| `DIFFWALK_ICONS` | `0`, `1` | `1` | `0` turns off Nerd Font icons |

## Usage

```bash
diffwalk                  # auto-pick the source ref, target is the working tree
diffwalk origin/master    # explicit source ref
diffwalk HEAD~5           # a commit works too
diffwalk --help           # usage and the environment variables
diffwalk --version
```

Run it from anywhere inside the repository. Every git call is made at the
repository root and paths are root-relative, so starting in a subdirectory
shows the same list as starting at the top.

Running diffwalk **outside** a git repository opens the repository picker
instead of failing: it scans the current directory up to two group levels
deep (`group/subgroup/repo`), shows the repositories as a tree with their
branch and a prompt-style status summary, and enters the usual single-repo
view when you pick one. `Esc` inside a repository returns to the list, so a
multi-repo review no longer needs a `cd` and a relaunch per project.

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

The source and target are shown as two chips in the top right of every
single-repository screen: `‹origin/master@f381757› → ‹feature/x@9ed9dc8›`.
Both chips are clickable, and `s` / `t` open the same pickers.

The source defaults to, in order: `origin/main`, `origin/master`, `origin/HEAD`,
the current branch's upstream, then a local `main` or `master`. Repositories
with no remote fall through to the local branches, so a plain `git init` works.
The target defaults to the **working tree**, meaning uncommitted changes on
HEAD.

Both ends are compared at their **fork point** (`git merge-base`), not at the
branch tips. A source branch that has moved ahead does not show up as changes
you made.

### Reviewing

The loop is: open a file, read it, go to the next one.

```
 diffwalk › tree › 7 files · 1 reviewed             ‹master@9bb61c1› → ‹feature/renewal@8b017d8›
────────────────────────────────────────────────────────────────────────────────────────
 scheduler/
 ├─  cmd/                                                                           1
 │  └─  M main.go                                                              +8 -2
 ├─  internal/                                                                    1/6
 │  ├─  logic/                                                                    1/4
 │  │  ├─  converter/                                                               1
 │  │  │  └─  D batch_renew.go                                                       D
 │  │  ├─  M batch_field_mapper.go                                             +8 -2
 │  │  ├─  M keyword.go                                                        +2 -1
 │  │  └─  A renewal_scan.go                                                       +13
 │  └─  repo/                                                                       2
 │     ├─  rpc/                                                                     1
 │     │  └─  M keyword.go                                                     +5 -1
 │     └─  A db_renewal.go                                                         +5
────────────────────────────────────────────────────────────────────────────────────────
 ↑↓ move  ⏎ open  space toggle reviewed  s source  t target  ? help     7/13 · rows 1-13
```

- **Status letters**: `A` added (green), `M` modified (yellow), `D` deleted (red).
- **Directories** show `reviewed/total` on the right when a review is in
  progress, just the total before it starts, and dim out completely when done.
- **Reviewed files** dim to grey. The state is the colour, with no marker
  character, so nothing shifts out of alignment.
- **Hidden generated files** do not appear at all; `a` includes them, dimmed.

Opening a file marks it reviewed. The diff page is a full screen; `n` / `N`
move to the next and previous file without going back to the tree. In the
sample above one file has been read, which is why `internal/` shows `1/6`.

```
 diffwalk › diff › M internal/logic/batch_field_mapper.go › changed hunks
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
 ↑↓ scroll  n/N file  f whole file/hunks  ← back                    +8 -2   1/15
```

`f` switches between **changed hunks only** (three lines of context) and the
**whole file**, which shows how an edit sits in its surroundings. From 151
terminal columns upward, delta switches to a side-by-side layout automatically;
below that it stays unified.

## Keys

**Repository picker (outside a git repository)**

| Key | Action |
|---|---|
| `↑` `↓` / `k` `j` | Move |
| `Enter` / `l` / `→` | Open the repository, or expand a group directory |
| `h` / `←` | Collapse the group directory, or go to its parent |
| `Tab` / `Space` | Fold or unfold a group directory |
| `g` / `G` | First / last row |
| `r` | Rescan repositories |
| `?` | Help |
| `q` / `Esc` | Quit |

See [Repository picker](#repository-picker) for the status markers.

**Tree**

| Key | Action |
|---|---|
| `↑` `↓` / `k` `j` | Move |
| `Enter` / `l` / `→` | Open the diff, or expand a directory |
| `h` / `←` | Collapse the directory, or go to its parent |
| `Space` | Toggle reviewed (on a directory: fold it) |
| `Tab` | Fold or unfold the current directory |
| `Shift+↓` / `Shift+↑` | Expand all / collapse all |
| `g` / `G` | First / last row |
| `a` | Include generated files |
| `s` / `t` | Choose the source / target ref |
| `r` | Reload the change list |
| `Esc` | Back to the repository list when opened from it, otherwise quit |
| `?` | Help |
| `q` | Quit |

**Diff**

| Key | Action |
|---|---|
| `↑` `↓` / `k` `j` | Scroll one line |
| `Space` / `Ctrl+D` / `PgDn` | Half a page down |
| `Ctrl+U` / `PgUp` | Half a page up |
| `g` / `G` | Top / bottom |
| `[` / `]` | Previous / next hunk |
| `/` | Search in the diff |
| `n` / `N` | Next / previous search match (falls back to next / previous file when no search is active) |
| `J` / `K` | Next / previous file |
| `f` | Whole file vs changed hunks |
| `Esc` | Back to the tree (after leaving search), or to the repository list when opened from it |
| `q` / `h` / `←` | Back to the tree (leaves search first) |

**Ref picker**

| Key | Action |
|---|---|
| `↑` `↓` / `k` `j` | Move within the focused column |
| `g` / `G` | First / last row |
| `Tab` / `←` / `→` / `h` / `l` | Switch column |
| `/` | Fuzzy-search the branch column |
| `Enter` | Choose the row under the cursor: the branch itself, or that commit |
| `s` / `t` | Switch to editing the other ref |
| `q` | Same as `Esc` |
| `Esc` | Leave the search, then close the picker |
| `Backspace` | Delete the last character of the query |

**Mouse**

- Click a row to select it; click it again to open the diff or fold the
  directory.
- The wheel scrolls the tree, the diff and the picker.
- Click a ref chip in the header to pick that ref. The chips are on every
  single-repository page, so this works from the tree, the diff, the picker
  and the help screen.
- In the picker, click a branch to load its commits; double-click a commit to
  choose it.
- Hold your terminal's bypass modifier (usually `Shift`) to select text.

The help screen (`?`) shows the same keymap, scrolls when the terminal is too
short for it, and closes with `Esc`.

## The ref picker

`s` and `t` open the source and target pickers. Both have the same shape: the
branches on the left, the commits of the selected branch on the right.

```
 diffwalk › refs › source ref                     ‹master@9bb61c1› → ‹feature/renewal@8b017d8›
 branches                                │  commits  in master
   feature/renewal                       │  * 9bb61c1  Alice Chen  3 weeks ago  initial import
 * master                                │
```

- `enter` on a branch chooses **the branch** (its tip); `enter` on a commit
  chooses that commit. To compare two branches, pick each one in its own
  picker — no trip through the commit column is needed.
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
  tightly the characters line up. While searching, printable characters go into
  the query instead of triggering shortcuts, so a branch name containing `s` or
  `t` can still be typed; only control keys act as commands.

Every chip in the header reads `name@commit`, so the two ends are directly
comparable. The name and the hash are coloured separately.

## Repository picker

Shown instead of the diff view when diffwalk starts outside a git work tree.
The list is a directory tree: intermediate group directories are collapsible
nodes, repositories are leaves. Each repository row shows its name, current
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

Selecting a repository with `Enter` enters the normal diffwalk view for it;
`Esc` returns to the picker (from the tree, or from the diff after leaving any
active search). Review marks are stored per repository under each repository's
own `.git/diffwalk/state.json`, so they are kept across visits.

## Generated files

Hidden by default, shown dimmed with `a`.

| Rule | Examples |
|---|---|
| Exact name | `go.sum`, `package-lock.json`, `yarn.lock`, `pnpm-lock.yaml`, `uv.lock`, `Cargo.lock` |
| Suffix | `.sum`, `.lock`, `_test.go`, `.pb.go`, `.gen.go`, `.min.js`, `.min.css` |

The lists live in `noisyNames` and `noisySuffixes` in `internal/diff/diff.go`.

## Design

### One frame for every page

There are five pages — tree, diff, ref picker, help, repository picker — and
all of them are built by the same `scaffold()`: title bar, rule, body, rule,
footer. The body is forced to exactly `bodyHeight()` lines, so the lower rule
and footer land on the same screen row on every page. Switching pages never
makes the frame jump.

Only the body differs between pages. On single-repository pages the right side
of the title bar carries the two ref chips; the repository picker has no
repository selected yet, so it shows the scan root there instead.

### Status is letters, icons are file types

Change status is `A` / `M` / `D` / `R`. A letter is unambiguous at a glance, while a
pencil glyph has to be learned. Icons are used only for file types, where the
glyph carries information the filename does not. With `DIFFWALK_ICONS=0`
directories fall back to `▸` / `▾` and file rows lose their glyph entirely;
nothing else changes.

### Colours live in one place

Themes are `Theme` values in `style.go`. No render function names a colour
directly, so `DIFFWALK_THEME=light` is a complete alternative rather than a set
of edits spread across the code.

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
list page, so rendering and click handling cannot disagree after scrolling or
when status lines appear.

## Limitations

- **No jumping to a line or symbol** — this is a reviewer, not an editor.
- Binary files are marked `bin` and the diff page shows git's own message.
- Requires `delta` for a readable diff; without it the raw unified diff is shown.

Review marks persist under `.git/diffwalk/state.json`, keyed by the comparison
range and guarded by each file's fingerprint on both ends; editing a file
invalidates its mark. Renames are detected and shown as `R`.

## Development

```bash
go build -o "$(go env GOPATH)/bin/diffwalk" ./cmd/diffwalk  # build
go test ./...                                   # unit tests
go test -bench . -benchtime 300x                # render benchmarks
go vet ./... && gofmt -l .                      # what CI checks
```

The code is organised as `cmd/diffwalk` (process entry), `internal/git` (git
command access), `internal/diff` (changed-file model, tree and noise filter)
and `internal/ui` (bubbletea model, pages and rendering).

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
/tmp/dwprev 110 30 dclick:6,4           # double-click the 4th row
```

| Argument | Meaning |
|---|---|
| `<w> <h>` | terminal size in cells (default `100 30`) |
| `click:X,Y`, `dclick:X,Y` | click at a 1-based screen cell |
| `wheelup:Y`, `wheeldown:Y` | wheel at a row |
| anything else | sent as a key; `enter`, `esc`, `tab`, `space`, `up`, `down`, `left`, `right`, `home`, `end`, `pgup`, `pgdown`, `shift+up`, `shift+down`, `shift+tab`, `ctrl+d`, `ctrl+u` are named, everything else is literal |

| Variable | Meaning |
|---|---|
| `DW_RAW=1` | escape ANSI sequences so the output is readable |
| `DW_BASE` | source ref to preview (default: the same auto-detection as the real run) |

## License

MIT — see [LICENSE](LICENSE).
