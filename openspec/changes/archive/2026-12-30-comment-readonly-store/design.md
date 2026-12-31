# Design: comment-readonly-store

## Decisions

1. `cmd/diffwalk/comment.go`:
   - `func (c *commentCLI) openRepoDBReadOnly() (*git.Repository, *store.DB, bool)`:
     discovers repo, `db, err := store.OpenReadOnly(repo)`, err → message + false; returns (repo, db, true) with db possibly nil.
   - `resolveCommentScopeReadOnly(sub, pf)` mirrors `resolveCommentScope` but calls `openRepoDBReadOnly` and skips `db.Close` nil issues (Close nil-safe).
   - `resolveCommentScope` stays write-open; change callers:
     - cmdList → `resolveCommentScopeReadOnly`
     - cmdExport → RO
     - cmdSummary → RO
     - cmdShow: uses `openRepoDB()` at line ~1843 → change to RO.
     - cmdScopes: inspect; list-only → RO, prune → write.
     - cmdSessions: openRepoDB at ~1670 → RO.
     - cmdSend: uses resolveCommentScope in comment_send.go → RO (send writes only file, not DB).
   - `scopeFromFlag` uses `db.ListScopes()` — nil-safe already (`if d == nil || d.sql == nil` guard present in ListScopes? verify: yes returns empty for nil d).
2. Tests in `cmd/diffwalk/comment_readonly_test.go`: on fresh DIFFWALK_HOME: list/export/summary/show/sessions/scopes/send --dry-run → exit 0/1(expected usage?) with no files created; check DIFFWALK_HOME dir untouched (still empty, not even created).
   - Note: `store.OpenReadOnly` does not create HomeDir; if DIFFWALK_HOME is a t.TempDir() (exists, empty), after commands `os.ReadDir(home)` must be empty.
3. Doc updates.
