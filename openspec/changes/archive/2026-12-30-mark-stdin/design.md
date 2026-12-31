# Design: mark-stdin

## Context

`cmd/diffwalk/ignore.go` has `splitStdinPaths(data, nullMode)` (round 202). `markCLI` currently lacks a stdin field. `cmdSet(args, add)` parses flags, rejects `--all`+pos, requires targets, resolves state, selects changed, applies marks.

## Decisions

1. `markCLI` gains `stdin io.Reader`; `runMarkCLI` sets `os.Stdin`; tests use `runMark` unchanged (nil stdin → `--stdin` reports "needs a standard input stream" exit 2).
2. `cmdSet`: valueFlags unchanged; boolFlags add `"stdin"`, `"null"`. Validation order:
   - `--all` with pos or `--stdin` → exit 2 mutually exclusive;
   - `--null` without `--stdin` → exit 2;
   - `--null` with `--json` → exit 2 (like ignore check);
   - `--scope` reject (existing);
   - missing target check: `!all && len(pos)==0 && !stdin` → exit 2 "need at least one changed file path (or --all, or --stdin)".
   - if `--stdin`: read all; read error → 2; `paths = append(pos, split...)`; if after reading no paths at all → exit 2 "no paths on standard input".
   - parse error flags → 2 (existing).
3. `cmdSet` passes `pf.pos = paths` (merged) to `selectChanged` for the non-all path.
4. Output in `applyMarks`: when `pf.bools["null"]` text separator is "\x00" instead of "\n" (for both normal and dry-run rows; `no files` also terminated? Keep `no files` newline — or NUL; define: NUL-terminated rows like ignore check; `no files` prints `no files\x00`). JSON unaffected (mutually exclusive).
5. Use `splitStdinPaths` from ignore.go.
6. Tests: cover all.
