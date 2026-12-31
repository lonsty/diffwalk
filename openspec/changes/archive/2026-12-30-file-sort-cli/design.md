# Design: file-sort-cli

## Decisions

1. Shared helper in `cmd/diffwalk/file_sort.go`:
   - `var fileSortKeys = []string{"path","size","added","deleted","status"}`
   - `type fileSortRow struct{ path, status string; added, deleted int }`
   - `sortFileRows(rows []fileSortRow, key string, reverse bool)` using sort.SliceStable with less per key; ties by path asc; then reverse whole slice if `reverse`.
   - `parseFileSort(raw string) (string, error)` like `cliSortKey`: empty → "path".
2. `mark list`: parse value flag `sort` + bool `reverse`; reject with `--stale`/`--scope`. Build rows from `res.Files` in path order first (already), sort with `sortFileRows`, write. `--json` Files array follows sorted order.
   - mark `--stale`/`--scope`: adding `--sort`/`--reverse` flags means they parse; explicitly reject when `pf.values["sort"] != ""` or `pf.bools["reverse"]` (exit 2).
3. `comment review`: add value flag `sort` and bool `reverse` to parseFlagsMulti; sort `res.Files` after building; for markdown pass the sorted res.Files (renderer already iterates res.Files for checklist and `sortCommentEntries` for comments).
4. Default path asc == existing order → byte stability.
5. Tests.
