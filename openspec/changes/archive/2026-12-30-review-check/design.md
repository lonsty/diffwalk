# Design: comment review --check

## Context

`cmd/diffwalk/comment_review.go` builds `reviewResult{Scope,Base,Head,Compare,Comments,Marks,Files}` where `res.Files[].Reviewed` is the fingerprint-verified mark, `res.Files[].Comments` are filtered counts, and `res.Comments` is the filtered summary. `cmdReview` currently returns 0 after writing text/JSON/markdown.

## Decisions

1. Parse `check` as a bool flag in `parseFlagsMulti` (`[]string{"json","markdown","check"}`).
2. Compute `pending := res.Marks.Unreviewed > 0 || res.Comments.Open > 0 || res.Comments.Outdated > 0`, `ok := !pending`.
3. JSON: add `Check *reviewCheckJSON `json:"check,omitempty"`` to `reviewResult`; `reviewCheckJSON{OK bool `json:"ok"`, Unreviewed int `json:"unreviewed"`, Open int `json:"open"`, Outdated int `json:"outdated"`}`. Only set when `--check`.
4. Text: after the file rows (or `no files` line), print `check   : ok` or `check   : pending (N unreviewed, M open, K outdated)` when `--check`.
5. Markdown: report unchanged; exit code follows the check.
6. Return `1` when `--check` and not ok; else `0`.
7. Tests: pass case (all reviewed + no comments) exit 0 with `check   : ok`; fail cases exit 1 with pending line; JSON check field; markdown exit code; filters (e.g. `--status resolved` makes open 0 but outdated counted separately; unreviewed unaffected by filters); read-only (no DB created); empty range: unreviewed 0 → exit 0 ok.
