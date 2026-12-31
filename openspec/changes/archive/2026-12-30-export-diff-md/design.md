# Design: comment export --include-patch

## Context

`cmd/diffwalk/comment.go` `cmdExport` builds `selected` via `exportSelection`, renders Markdown with `comment.FormatWithOptionsCount` and JSON with `exportJSON`. `comment.FormatWithOptions` lives in `internal/comment/export.go`.

## Decisions

1. Flags: `parseFlagsMulti` bools for `export`: `{"json","include-resolved","include-patch"}`. No other validation needed.
2. Patch source: `loadFilePatchProvider(repo, spec)` returns `func(path string) string`:
   - for derived specs only (`spec.derived && spec.repo != nil`); otherwise nil (unknown) → warn once to stderr "diff context unavailable for this scope; --include-patch skipped".
   - cache map[path]string; on demand call `repo.FileDiffOpts(spec.mode, baseRev, head.Rev(), path, oldPath, false, ignoreWS=false)`; oldPath resolved from changed-file list (`repo.ListChanged(mode, baseRev, head.Rev(), nil)` map path→OldPath; if file not in list → "" (skip)).
   - Trim to at most `patchMaxHunks = 3`, `patchMaxLines = 60`. Format: the raw unified diff text's hunk section (drop the file header lines `diff --git`, `index`, `---`, `+++`), each hunk is lines starting at `@@`; accumulate. If more than 3 hunks add `... (N more hunks)`. If accumulated lines > 60, truncate at 60 and add `... (truncated)`.
   - `patchFor` returns "" when no diff or file not in change list (caller skips the code block).
3. Markdown rendering: cannot use `comment.FormatWithOptions` unchanged. New helper in `internal/comment/export.go`: `FormatOptions` gains `PatchFor func(path string, c Comment) string`? Simpler: add `PatchFor func(path string) string` to `FormatOptions` and after each thread's messages render:
   ```
   ```diff
   <patch>
   ```
   ```
   Note: a single file can have several comments; the patch is per file but rendered per comment thread (matching the comment's anchor hunk is nicer: choose hunk containing the comment's line). Simpler per-file patch: render after the thread's messages. Could be verbose. Acceptable given truncation. Hmm — better: include only the hunk containing the comment line: `patchForHunk(path, line int) string` picks the hunk whose line range covers the comment's new/old line; fall back to first hunk. Design decision: per-comment hunk.
   - Change formatWithOptions to accept `opts.PatchForHunk func(path string, c Comment) string`; when set and non-empty, write "\n```diff\n" + patch + "\n```\n".
   - Existing FormatOptions zero value unchanged → byte stability guaranteed.
4. JSON: `cliExportResult` comments gain `Patch string `json:"patch,omitempty"`` set when `--include-patch` and non-empty. `exportJSON` needs the provider: add param `patchFor func(path string, c comment.Comment) string`.
5. Tests cover default byte-unchanged by comparing export output with/without flag on same fixture? Default is existing tests. Add new tests.
