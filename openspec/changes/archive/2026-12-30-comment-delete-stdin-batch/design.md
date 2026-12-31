# Design

## Store

```go
type MessageDelete struct {
    ID  string
    Seq int // 0 = delete the whole thread; >= 2 = delete that reply message
}
func (d *DB) DeleteMessages(deletes []MessageDelete) ([]comment.Comment, error)
```
单事务内逐条：
- 查 `comments` 存在性（不存在 → `&MissingCommentError{ID}`）；
- `Seq == 0`：touchScopeTx，DELETE messages + comments；
- `Seq == 1`：返回 `&RootMessageDeleteError{ID}`；`Seq < 0` 视为错误；`Seq >= 2`：DELETE message（无行 → `&MessageNotFoundError{ID,Seq,Count,MaxSeq}`），更新 comments.updated_at，touchScopeTx；
- 每条后 `getCommentTx` 读回（线程删除时构造删除前快照，读回发生在删除前）；`out` 按输入行序追加；scope touch 可重复调用（幂等更新时间）。
错误时 `inTx` 回滚，返回 nil。

## CLI

- `commentDeleteLine{Line int; ID string; Seq *int}` + `parseCommentDeleteBatch(data)`：`decodeJSONLine`，id TrimSpace 必填；seq 用 `json.RawMessage`（缺省 nil=整线程；`null`、非整数、`<2` → `line N: seq needs a message number >= 2`）；重复 `(id, seq)` 拒绝 `duplicate delete for <id> message <seq> (already on line M)`（seq 缺省用 0 表示整线程）；空 → `no deletes on standard input`。
- `cmdDeleteBatch(pf)`：先校验冲突标志与位置参数、requireActor、stdin 存在；解析行；打开可写 DB；构造 `[]store.MessageDelete`；调 `db.DeleteMessages`；错误时按 MissingCommentError/RootMessageDeleteError/MessageNotFoundError 映射到 `line N: ...; batch rolled back, nothing deleted`（exit 1）；`--json` → `encodeCLIComments(repo, db, updated, "delete")`；文本按行输出（行 Seq==0 → `<id> deleted`；Seq>=2 → `deleted <id> message <seq> (<len(Messages)> messages)`）。
- `cmdDelete`：在 `--seq` 分支之前处理 `pf.bools["stdin"]`（且 `--seq` 与 `--stdin` 同用报错）；flag 扫描加 `"stdin"`。
- completion `delete` 加 `--stdin`。
