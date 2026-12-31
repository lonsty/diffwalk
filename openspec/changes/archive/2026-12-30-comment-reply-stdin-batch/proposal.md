# Proposal: comment reply --stdin 批量 JSONL 回复

## Why

`comment add --stdin` 与 `comment move --stdin` 已支持 JSONL 批量输入并保证原子性，但 `comment reply` 仍一次只能回复一条评论。评审脚本/代理在多条评论上统一回复或批量 resolve 时只能循环调用，中途失败会留下半套回复，且退出 2/1 的错误定位困难。本轮让 `comment reply` 支持 `--stdin`，复用现有 JSONL 校验风格，在 store 层用单事务批量追加回复，全有或全无。

## What Changes

- `diffwalk comment reply --stdin --as NAME [--resolve|--reopen] [--json]`：
  - 从标准输入读取 JSONL，每行 `{"id": "c-...", "message": "..."}`（空行跳过）；`id` 必填、`message` 去空白后非空；同一 id 可出现多行（按行序依次追加回复）；
  - `--stdin` 与位置 id、`--message` 互斥（退出 2）；`--resolve` 与 `--reopen` 仍互斥（退出 2）；缺少 `--as` 退出 2；空 stdin 退出 2；输入错误带 `line N:` 前缀退出 2；
  - 全部行先校验，再以单个事务写入 store 新增的 `AddReplies`；任何一行 id 不存在/不属于本仓库时整批回滚并以退出码 1 失败，错误指明行号；不留下部分回复；
  - 文本每行输出 `replied to <id> (message N, open|resolved)`，`--json` 输出 `cliComment` 数组（outdated 状态与单条 `reply --json` 同样相对当前 work tree 派生）；
  - 不改变单条 `comment reply <id> --message ...` 的既有行为。
- `internal/store/store.go` 新增 `ReplyInput` 与 `AddReplies(inputs, actor)`（单事务，按行序追加消息，支持 resolve/reopen/保持 updated_at，MissingCommentError 回滚）。
- completion（`reply` 加 `--stdin`）、`commentUsage`、README、spec delta（`comment-cli`）更新；新增 `comment_reply_batch_test.go`；store 单测 `AddReplies`。

## Assumptions

- `--resolve`/`--reopen` 是整批标志（作用于每一行），行内不提供单独的 resolve 字段；需要混合状态时用户可分批调用或先回复再 resolve。
- 重复 id 合法：每行追加一条独立回复，seq 依次递增。
