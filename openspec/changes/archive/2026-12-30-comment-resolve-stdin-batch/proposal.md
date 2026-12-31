# Proposal: comment resolve/reopen --stdin JSONL 批量状态切换

## Why

`comment add/move/reply/edit/delete` 都已有 `--stdin` JSONL 批量模式，但 `resolve` 与 `reopen` 仍只能通过命令行位置 id、逗号分隔 id 或 `--all` 过滤选择，脚本无法一次原子地对指定的一组不同目标混合解决/重开（例如一行一个 `{"id","resolve":true|false}`）。本轮为 `comment resolve --stdin` 与 `comment reopen --stdin` 增加 JSONL 批量模式，共享同一解析器与存储事务。

## What Changes

- `diffwalk comment resolve --stdin --as NAME [--json]` 与 `diffwalk comment reopen --stdin --as NAME [--json]`：标准输入 JSONL，每行 `{"id":"..."}`（按子命令语义解决或重开）或 `{"id":"...","resolve":true|false}`（行级覆盖：true=解决、false=重开；未知字段拒绝）；空行跳过；id 必填；重复 id 拒绝（`duplicate action for <id>`）；`resolve` 字段若出现必须为布尔值（字符串/数字/null 拒绝）；空输入退出 2。
- 存储新增 `SetResolvedEach([]ResolveInput, actor) ([]comment.Comment, error)`：单事务按行序对每个 id 应用其 resolved 状态（与 SetResolvedMany 相同的 resolved/resolved_by/resolved_source/resolved_at/updated_at 更新），缺失/外仓库 id 返回 `*MissingCommentError` 并整批回滚；返回更新后的评论快照（按行序）。
- `--stdin` 与位置 id、`--all`、`--dry-run` 及 `--all`-only 过滤/scope 标志（`--status/--path/--author/--text/--scope/--base/--head/--compare/--since/--until`）互斥（退出 2）；缺少 `--as` 退出 2。
- 输出：文本每行 `<id> resolved by <as>` 或 `<id> reopened by <as>`；`--json` 输出评论对象数组（与 reply/edit/delete 批一致，scope 由调用方传入）。
- completion：`resolve`/`reopen` 补全加 `--stdin`；usage/README/主 spec 同步。
- 测试：`internal/store/set_resolved_each_test.go` 覆盖混合顺序、回滚、缺失 id；`cmd/diffwalk/comment_resolve_batch_test.go` 覆盖解析错误、未知字段、重复 id、布尔校验、冲突标志、文本/json、回滚。

## Assumptions

- 行级 `resolve` 字段名与子命令动词一致；省略时用子命令语义。
- 输出顺序与输入行序一致。
