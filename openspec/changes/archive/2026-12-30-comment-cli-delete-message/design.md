# Design

## Store

```go
// ErrRootMessageDelete 或专用错误类型
type RootMessageDeleteError struct{ ID string }
func (e *RootMessageDeleteError) Error() string {
    return fmt.Sprintf("comment %s message 1 is the root message; delete the comment instead", e.ID)
}

func (d *DB) DeleteMessage(id string, seq int) (comment.Comment, error)
```

事务内：
1. `SELECT COUNT(1) FROM comments WHERE repo_key=? AND id=?`；0 → `ErrCommentNotFound`。
2. `seq <= 1` → `&RootMessageDeleteError{ID: id}`（在评论存在校验之后，避免隐藏 not found）。
3. `DELETE FROM messages WHERE comment_id=? AND seq=?`；RowsAffected==0 时查 `COUNT(1) FROM messages WHERE comment_id=?` 返回 `&MessageNotFoundError{ID: id, Seq: seq, Count: count}`。
4. `UPDATE comments SET updated_at=? WHERE repo_key=? AND id=?`；`touchScopeTx`；`getCommentTx` 回读返回。

## CLI

`cmdDelete` 开头解析 `parseFlags(args, []string{"as", "seq", "scope", "base", "head", "compare"}, []string{"all", "json", "dry-run"})`（删除模式不需要 filter 列表，但 parseFlagsMulti 保留 multi flags 以复用现有互斥检查；简化：`--seq` 走独立分支，复用 parseFlagsMulti 的 flags 以保持互斥错误一致）。检测 `seqRaw, hasSeq := pf.values["seq"]`：

- 有 `--seq` 时：拒绝 `--all`、多 ID（`len(ids) != 1`）、`--dry-run`、`--scope/--base/--head/--compare`（与非 `--all` 一致）、`--status/--path/--author/--text`（`only applies with --all`）；要求 `--as`；解析正整数，`seq == 1` → `diffwalk comment delete: cannot delete the root message (delete the whole comment instead)` 退出码 2；`seq <= 0`/非数字 → `--seq must be a positive message number (got %q)` 退出码 2。
- 调用 `db.DeleteMessage(id, seq)`；`*RootMessageDeleteError` → 退出码 2（防御）；`*MessageNotFoundError` → 退出码 2 打印其 Error()；`ErrCommentNotFound` → `failLookup` 退出码 1。
- `--json` → `c.encodeCLIComment(repo, db, cm, "delete")`（输出删除后的线程，`messages` 不含被删 seq）。
- 文本：`deleted <id> message N (<K> messages)`，K = `len(cm.Messages)`。

`commentUsage` 增加 `diffwalk comment delete <id> --seq N --as NAME [--json]` 行与说明；`delete` 整条模式不变。

## Export 提示

`internal/comment/export.go` 在 `edit with:` 后加：
`delete with: diffwalk comment delete <id> --seq N --as Claude`
（删除一条回复；整条删除用 `delete <id> --as Claude` 也可，但提示保持最小）。更新 `export_test.go` 头部期望与 README 中 `export --json` 的 `text` 描述（若提到提示行）。主 spec comment-cli 的 export 头部 requirements 同步。

## 测试

- `store_test.go` `TestDeleteMessage`。
- `cmd/diffwalk/comment_test.go` `TestCommentCLIDeleteMessage`。
- `internal/comment/export_test.go` 头部提示行。
