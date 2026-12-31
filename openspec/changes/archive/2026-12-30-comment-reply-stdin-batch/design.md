# Design

## store.AddReplies

```go
type ReplyInput struct {
    ID      string
    Body    string
    Resolve bool
    Reopen  bool
}
func (d *DB) AddReplies(inputs []ReplyInput, actor Actor) ([]comment.Comment, error)
```

- 空 inputs 返回空切片、nil（不开启事务）。
- 单事务 `d.inTx`：逐项 `SELECT MAX(seq) FROM messages WHERE comment_id=?`（事务内可见前一项刚插入的消息，因此重复 id 的 seq 正确递增）；无消息（NULL）或评论行不存在于 `repo_key` 时返回 `&MissingCommentError{ID}`，整个事务回滚；插入 `messages`；(resolve 优先于 reopen；否则只更新 `updated_at`)；`touchScopeTx`；`getCommentTx` 读回并 append 到结果。
- 校验：`Body == ""` 直接返回 `errors.New("empty reply")`（CLI 已在解析阶段拒绝空 body，store 层保留防御）。

## CLI parse & validation

- 新增 `commentReplyLine{Line int; ID string; Message string}`；`parseCommentReplyBatch(data string)` 跳过空白行，JSON decode 错误/缺 id/空 message 返回 `line N: ...` 错误；空批量返回 `no replies on standard input`。
- `cmdReply` 解析 bool 增加 `stdin`：
  - `--stdin`：位置参数必须为空（否则 `--stdin does not take comment ids`，退出 2）；`--message` 被显式提供（`__seen_message` 或 value 非空）时拒绝（`--stdin cannot be combined with --message`，退出 2）；requireActor；stdin 非空；读 stdin 解析；空输入退出 2。
  - 非 `--stdin`：保持原有单条逻辑完全不变。
- 执行：`db.AddReplies(inputs, actor)`；`MissingCommentError` 用行号映射（同 move --stdin 的 `lineOf`），输出 `line N: comment "id" not found in this repository; batch rolled back, no replies added` 退出 1；其他错误原样退出 1。
- 文本输出：对每条读回的 cm 求 `seq := last message Seq`，`status := open|resolved`；`replied to <id> (message <seq>, <status>)`。
- `--json`：新增 `encodeCLIComments(repo, db, cms, sub)`：派生当前 scope 一次，加载 checked 快照计算 outdated；每条评论查 `db.CommentScope(cm.ID)`，若 scope 与派生 scope 一致且快照含该评论则 outdated 来自 outdatedMap，否则 outdated=false, outdatedUnknown=true（与 `encodeCLIComment` 单条语义一致）；输出数组。

## Usage/completion/README

- `commentUsage` 增加 `diffwalk comment reply --stdin --as NAME [--resolve|--reopen] [--json]` 及说明。
- completion `reply` flags 增加 `--stdin`。
- README Comment CLI 用法与说明补充 batch JSONL 描述。

## 测试

- `internal/store/store_test.go`（或新 `add_replies_test.go`）：批量追加、重复 id seq 递增、resolve/reopen、缺失 id 回滚全批、空输入。
- `cmd/diffwalk/comment_reply_batch_test.go`：成功文本/JSON（outdated 标志）、重复 id、resolve 标志、逐项输入错误（line N、退出 2）、互斥（位置 id/--message/--resolve+--reopen）、缺 --as、空 stdin、缺失 id 回滚（退出 1 含行号）、单条行为回归。
