# Proposal: comment delete --stdin JSONL 批量删除（线程与回复消息）

## Why

`comment reply`、`edit`、`add`、`move` 都已有 `--stdin` JSONL 批量模式，但 `delete` 只能通过命令行位置参数或 `--all` 过滤选择，脚本无法一次原子地删除一组指定线程/回复消息（例如清理一批 outdated 线程并同时删掉某线程的一条回复）。本轮补齐 `comment delete --stdin`，在单个事务内按输入顺序执行并保持任一失败整批回滚。

## What Changes

- `diffwalk comment delete --stdin --as NAME [--json]`：标准输入为 JSONL，每行 `{"id":"..."}` 删除整个线程，或 `{"id":"...","seq":N}`（N>=2）删除该线程第 N 条回复消息（保留根消息/其余消息/状态）；空行跳过；每行校验 id 必填、seq 若出现必须为 >=2 的整数（`seq:1`、`seq:0`、`seq:null`/非整数拒绝）；重复 `(id,seq)` 行拒绝；空输入退出 2。
- 存储新增 `DeleteMessages([]MessageDelete) ([]comment.Comment, error)`：单事务按序执行消息删除与整线程删除，校验缺失 id（`MissingCommentError`）、根消息删除（`RootMessageDeleteError`，seq<=1）、消息不存在（`MessageNotFoundError`），任一失败回滚整批；每条受影响线程刷新 `updated_at` 并触达 scope 活动时间；返回每次删除后的线程快照（按行序）。
- `--stdin` 与位置 id、`--all`、`--seq`、`--dry-run`、过滤/scope 标志（`--status/--path/--author/--text/--scope/--base/--head/--compare/--since/--until`）互斥（退出 2）；`--as` 必需。
- 输出：文本每行删除消息时 `deleted <id> message <seq> (<n> messages)`、删除线程时 `<id> deleted`；`--json` 输出数组（`encodeCLIComments`，与 reply/edit 批一致）。
- completion：`delete` 补全加 `--stdin`；usage/README/主 spec 同步。
- 测试：`internal/store/delete_messages_test.go` 覆盖混合批次原子性/回滚与错误类型；`cmd/diffwalk/comment_delete_batch_test.go` 覆盖 JSONL 解析错误、冲突标志、文本/json 输出、回滚、重复行、单条消息删除。

## Assumptions

- 同一批中可先删消息再删整个线程（按行序执行）；重复删除同一消息会在该行报消息不存在并整批回滚。
- 输出顺序与输入行序一致。
