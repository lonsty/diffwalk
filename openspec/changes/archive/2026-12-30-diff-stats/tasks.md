# Tasks

- [x] 1. Add `cmd/diffwalk/stats.go` implementing aggregation, text output, `--by-dir` table and `--json` output.
- [x] 2. Dispatch `stats` in `main.go` and add the usageHead line.
- [x] 3. Extend `completion.go` with the `stats` top-level command and its flags.
- [x] 4. Add `cmd/diffwalk/stats_test.go` covering text, JSON, `--by-dir`, empty change, low-attention split, binary files, flag errors, read-only (no DB created).
- [x] 5. Update README (`## Stats`), run gates and review; sync spec delta into `openspec/specs/cli-stats/spec.md` and archive next.
