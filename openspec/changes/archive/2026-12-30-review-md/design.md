# Design: comment review --markdown

## Context

`cmd/diffwalk/comment_review.go` has `cmdReview` producing `reviewResult` with `Files []reviewFileJSON`, `Marks reviewMarksJSON`, `Comments reviewSummaryJSON`, and the filtered comment counts. It also loads `comments` and `outdated` maps. `comment.FormatWithOptions` is for the Claude export format with its own header/commands; we do NOT reuse it because the review report is a human summary (checklist + comments), not a prompt.

## Decisions

1. New file `cmd/diffwalk/comment_review_md.go` with `renderReviewMarkdown(repoName string, res reviewResult, kind string, filtered map[string]map[string]comment.Comment, outdated map[string]map[string]bool, known bool, filterSet map[string]bool) string`.
   - The renderer works from the same filtered comments map so the Comments section matches the comment counts (status filter applied).
   - Determinism: sort paths ascending; comments per path sorted by line, created, id (reuse `comment.Line` and sort).
   - File checklist lines: `- [x] \`path\` (+1 -1) — 2 open, 1 resolved` or `- [ ] \`path\` (low) — ...`; if no comments for the file, omit the ` — ...` tail; if `low` add ` (low)` before the comment tail? Design: `- [ ] \`site_snap_test.go\` (low) — 0 comments`? Simpler: `- [x] \`path\` (+A -D) — <counts>` only when the file has >=1 (filtered) comment; low files get ` *(low attention)*` appended after path. Status letter: only shown for non-M? Keep simple: no status letter in checklist? Spec says "status 为 A/M/D/R 时附加在路径后" — decisions: show only when not M, as `[A]`? Let's not include status in markdown to keep clean? The spec I wrote includes status; implementation: `- [x] \`path\` (+A -D) \`D\``? Hmm. Let's simplify: status shown as prefix in code style only when not M: `- [x] **A** \`path\` (+A -D)`. We'll write spec to match implementation.
2. `--markdown` and `--out FILE` flags added to parseFlagsMulti (value "out", bool "markdown"). Mutual exclusion: `--markdown` with `--json` exit 2; `--out` without `--markdown` exit 2; `--out` empty rejected by parser.
3. Write with `writeExportFile(outPath, md)` (same atomic helper as export). Confirmation line `exported review to <path>` on stdout.
4. Report header:
```
# Review: <repo> — <scope> (<mr|range>)

- base: `<base>`
- head: `<head>`
- compare: <mode>
- marks: 1/3 reviewed (33%)
- comments: 3 (open 2, resolved 1, outdated 0)

## Files

- [x] **M** `a.txt` (+1 -1) — 2 open, 1 resolved
- [ ] `b.txt` (+1 -1)
- [ ] `pkg/x_test.go` (+1 -1) (low)

## Comments

### a.txt:2 — open · ann

> TWO
...
```
Hmm — need the comment body content. The `reviewResult.Files` has counts only; the renderer takes the filtered comments map directly. For each file (path in files order), each matching comment (sorted), output:
```
### `path` line N — <status>

- author: ann · 1 message

> message body...
```
Keep it modest:
```
### path:line (status)

**ann** · 2026-12-31:
> body
```
Let's write realistic markdown:

```
## Comments

### `a.txt:2` — open

**ann** (human) · 2026-12-31 10:00:

> root body line 1
> root body line 2

- reply by **Claude** (claude) · 2026-12-31 10:01: reply body
```
Timestamps: use UTC RFC3339 short (2006-01-02 15:04 UTC) deterministic. If timestamp zero, omit.

5. Comments only include those matching the filters (the filtered map). File checklist counts use the same filtered counts (already in res.Files[].Comments which are filtered).
