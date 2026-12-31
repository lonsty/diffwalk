# Design

## Store

```go
type ResolveInput struct {
    ID       string
    Resolved bool
}
func (d *DB) SetResolvedEach(inputs []ResolveInput, actor Actor) ([]comment.Comment, error)
```
单事务按输入序：UPDATE comments 的 resolved/resolved_by/resolved_source/resolved_at/updated_at（resolved=false 时清空 resolved_by/source 并置 resolved_at NULL，与 SetResolvedMany 一致）；RowsAffected==0 → `&MissingCommentError{ID}` 回滚；touchScopeTx；getCommentTx 读回追加。空输入返回空切片。

## CLI

- `commentResolveLine{Line int; ID string; Resolve *bool}` + `parseCommentResolveBatch(data)`：`dec.DisallowUnknownFields` + 拒绝尾随内容；`resolve` 用 `json.RawMessage`，出现时必须为 JSON 布尔（`null`/字符串/数字 → `line N: resolve needs true or false`）；id TrimSpace 必填；重复 id 拒绝 `line N: duplicate action for <id> (already on line M)`；空 → `no actions on standard input`。
- `cmdResolveBatch(sub string, resolved bool, pf parsedFlags)`：校验位置参数/冲突标志（`--stdin does not take comment ids`、`--stdin cannot be combined with --all`、`--stdin does not support --dry-run`、过滤 flag `--X only applies with --all`）；读 stdin 解析；构造 `[]store.ResolveInput`（行无 Resolve 时用子命令 resolved）；调 `db.SetResolvedEach`；MissingCommentError 映射到 `line N: comment ... not found in this repository; batch rolled back, nothing changed`（exit 1）；`--json` → `encodeCLICommentsScoped(repo, db, updated, scopes, sub)`（SetResolvedEach 在事务内带回每行 scope，避免提交后再查库）；文本按行输出 `<id> resolved by <as>` 或 `<id> reopened by <as>`。
- `cmdResolve` flag 扫描加 `"stdin"`；在 `--all` 分支前处理 `pf.bools["stdin"]`。
- completion `resolve`/`reopen` 加 `--stdin`。
