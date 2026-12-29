# Proposal: 基线提交记录合并为单次写语句

## Why

`model.applyReloadResult` 每次 reload 成功都会调用 `store.RecordBase(scope, baseCommit)`（`internal/ui/model.go`），而 `RecordBase` 先 `MetaBase` 做一次 `SELECT`，不同时再 `ensureScopeDS` 做一次 upsert。`ensureScope`/`ensureScopeDS` 本身就是 `INSERT ... ON CONFLICT DO UPDATE ... base_commit=CASE WHEN excluded.base_commit<>'' THEN ... ELSE base_commit END`，无变化时也安全写入相同值；当前实现每次 reload 至少 1 次 SELECT，基线变化时 2 次往返。`SaveMarks` 已经含 `ensureScope`，但 reload 路径（无 mark 变化）仍走 `RecordBase`。成熟存储层用单条幂等 upsert 完成记录。

## What Changes

- `RecordBase` 改为直接执行单条幂等 upsert（等价于 `ensureScopeDS(scope,"","",baseCommit)`，保留 `base_commit` 不变语义：传入非空才更新；同时 `updated_at` 更新与原有 ensureScopeDS 一致），去掉前置 `MetaBase` 查询。
- `MetaBase` 保留（reload 仍需读取用于 `baseBefore` 通知）。
- 结果语义一致：scope 行存在且 `base_commit` 记录为 baseCommit；其他列保持。

## Capabilities

### New Capabilities

（无）

### Modified Capabilities

- `comment-storage`: 基线提交记录用单条幂等 upsert 完成，不再先查询再写，结果一致且减少数据库往返。
