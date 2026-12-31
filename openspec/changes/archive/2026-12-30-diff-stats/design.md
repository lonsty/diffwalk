# Design: diff-stats

## Decisions

1. New file `cmd/diffwalk/stats.go`: `runStatsCLI(stdout, stderr io.Writer, dir string, args []string) int`, `statsCLI{stdout, stderr, dir}` with `run(args)` for tests. Dispatch in `main.go` before TUI flag parsing.
2. Flags via `parseFlags`: value `base/head/compare/scope`; bool `json/by-dir`; positional rejected; `--scope` rejected with exit 2 (stats derives scope from the work tree, like mark).
3. Reuse `discoverFromDir`, `deriveScope`, `changedFilesForSpec("diffwalk stats", c.stderr, repo, spec)` (from mark.go) — no database opened. `changedFilesForSpec` already applies ignore rules and low-attention flags.
4. Aggregation:
   - `statsTotals{Files, LowAttention, Added, Deleted int}` for whole set.
   - `attention` group = non-low files; `low` group = low-attention files; both carry `{files, added, deleted}`.
   - `files` = `{total, lowAttention}`.
   - Directory key: root file -> `.`; other -> first path segment (`strings.SplitN(path, "/", 2)[0]`). Sort dir keys ascending.
5. JSON types:
```go
type statsFilesJSON struct { Total int `json:"total"`; LowAttention int `json:"lowAttention"` }
type statsGroupJSON struct { Files int `json:"files"`; Added int `json:"added"`; Deleted int `json:"deleted"` }
type statsDirJSON struct { Dir string `json:"dir"`; Files int `json:"files"`; Added int `json:"added"`; Deleted int `json:"deleted"`; LowAttention int `json:"lowAttention"` }
type statsResult struct {
  Base string `json:"base"`; Head string `json:"head"`; Compare string `json:"compare"`
  Files statsFilesJSON `json:"files"`; Added int `json:"added"`; Deleted int `json:"deleted"`
  Attention statsGroupJSON `json:"attention"`; Low statsGroupJSON `json:"low"`
  Dirs []statsDirJSON `json:"dirs,omitempty"`
}
```
`dirs` is initialized to empty slice when `--by-dir` so JSON shows `[]`.
6. Text output (labels padded to width 9 + `: `):
```
files     : 3 (1 low-attention)
added     : +12
deleted   : -5
attention : 2 files  (+11 -5)
low       : 1 file   (+1 -0)
```
Empty change: single line `no files`.
`--by-dir` table header `dir    files  added  deleted  low`; columns right-aligned for numbers, min widths: dir 5, files 5, added 5(+sign counts) via `fmt` tabs; sums shown with `+`/`-` signs like the summary.
7. Docs: `main.go` dispatch + usageHead line; `completion.go` group `stats` with subs nil? Add a top-level group with `subs: []string{"help"}`? Simpler: add stats flags to `completionTopFlags` mirrored structure — check how top-level handles doctor/completion. Let's look at completion.go top-level generation first and extend the same way (add `stats` as a top-level command with flags `--json --by-dir --base --head --compare`).
8. README new section `## Stats` after `## Doctor`.
9. Tests `cmd/diffwalk/stats_test.go` modeled on doctor/mark tests: temp git repo, runStats with buffers, check text/JSON/`--by-dir`/empty/binary/low-attention/errors/no DB created.
