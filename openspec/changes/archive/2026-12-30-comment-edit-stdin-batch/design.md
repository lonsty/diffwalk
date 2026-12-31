# Design

## store.EditMessages

```go
type MessageEdit struct {
    ID   string
    Seq  int
    Body string
}
func (d *DB) EditMessages(edits []MessageEdit) ([]comment.Comment, error)
```

- 空 inputs 返回空切片；任何 `Body == ""` 或 `Seq < 1` 在开事务前直接返回错误（防御，CLI 已校验）。
- 单事务 `inTx`：
  - 先确认评论属于本 `repo_key`：`SELECT COUNT(1) FROM comments WHERE repo_key=? AND id=?`，为 0 返回 `&MissingCommentError{ID}`；
  - `UPDATE messages SET body=? WHERE comment_id=? AND seq=?`；`RowsAffected==0` 时查询 `COUNT(1), COALESCE(MAX(seq),0)` 并返回 `&MessageNotFoundError{ID, Seq, Count, MaxSeq}`，事务回滚；
  - `UPDATE comments SET updated_at=? WHERE repo_key=? AND id=?`；
  - 每个评论只调用一次 `touchScopeTx`（用 map 去重，因为同一批可编辑同一评论的多条消息）；
  - 每次编辑后 `getCommentTx` 读回并 append（同 id 多行时后一次包含前一次修改）。
- 因错误全部从 `inTx` 返回，任意行失败整批回滚。

## CLI

- 新增 `commentEditLine{Line int; ID string; Seq *int; Message string}` 与 `parseCommentEditBatch(data string) ([]commentEditLine, error)`；用 `decodeJSONLine` 做严格单值解码；默认 Seq=1；校验 id、message（trim 后非空）、seq >= 1；以 `id + "\x00" + itoa(seq)` 检测批内重复并报 `line N: duplicate edit for <id> message <seq> (already on line M)`；空批 `no edits on standard input`。
- `cmdEdit` bool flags 增加 `stdin`；`pf.bools["stdin"]` 时进入 `cmdEditBatch(pf)`。
- `cmdEditBatch`：
  - 位置参数存在 -> `--stdin does not take comment ids` 退出 2；`--message` 或 `--seq` 在 `pf.values` 中出现（含显式空值）-> `--stdin cannot be combined with --message/--seq` 退出 2；requireActor；stdin 非空；读取并解析；
  - `db.EditMessages(edits)`；`*MissingCommentError` 用行号映射输出 `line N: comment "id" not found in this repository; batch rolled back, no edits applied` 退出 1；`*MessageNotFoundError` 找批内匹配 (ID, Seq) 的首行并输出 `line N: <MessageNotFoundError 文案>; batch rolled back, no edits applied` 退出 1；其他错误原样退出 1；
  - 文本逐条 `edited <id> (message <seq>, <open|resolved>)`（seq 取该编辑行的输入 seq，读回评论的状态）；`--json` 调 `encodeCLIComments(repo, db, updated, "edit")`。

## Usage/completion/README

- `commentUsage` 增加 `diffwalk comment edit --stdin --as NAME [--json]` 与说明段。
- completion `edit` flags 增加 `--stdin`。
- README Comment CLI 用法与说明补充。

## 测试

- `internal/store/edit_messages_test.go`：批量编辑 root/reply、同评论多点编辑、缺 id/缺 seq 回滚、空 body/非法 seq、空批次、updated_at 与消息作者/seq 保持。
- `cmd/diffwalk/comment_edit_batch_test.go`：成功文本/JSON、默认 seq、逐项输入错误（line N、退出 2）、互斥（位置 id/--message/--seq=/空值）、缺 --as、空 stdin、缺失 id seq 回滚（退出 1 带行号）、批内重复 (id,seq)、单条行为回归。
