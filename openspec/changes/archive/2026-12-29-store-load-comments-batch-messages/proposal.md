# Proposal

## Why

`DB.LoadComments` 在读取一个范围的评论后，对每条评论单独调用 `d.messages(c.ID)` 执行一次 `SELECT ... FROM messages` 查询：TUI 打开文件、刷新、每次写前重读都会调用 `LoadComments`，评论多时形成 N+1 次查询，随线程数线性增加数据库往返。成熟实现（如任何 SQLite 应用）用一次 JOIN/`IN` 查询批量取回消息。

## What Changes

- `LoadComments` 改为一次查询取回该范围全部消息（`messages` 按 `comment_id` 关联当前范围的评论，`ORDER BY comment_id, seq`），在内存中按评论 ID 分组装配，保留既有排序（评论按 `created_at, id`，消息按 `seq`）与空消息容错行为。
- `GetComment` 保持按单条评论读取不变。

## Capabilities

### New Capabilities

（无）

### Modified Capabilities

（无；本 change 通过 `comment-storage` 的 ADDED 需求约束重读查询次数）

## Impact

- 代码：`internal/store/store.go`（`LoadComments` 与消息批量查询 helper）。
- 测试：`internal/store` 增加批量重读的结果一致性与查询次数回归测试；验证 `internal/ui` 既有评论测试无回归。
- 不改变数据库 schema、对外方法与 CLI 输出。
