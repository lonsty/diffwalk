# Design

## Context

`RecordBase(scope, baseCommit)` 当前：`if d.MetaBase(scope) == baseCommit { return }` 然后 `ensureScopeDS(scope, "", "", baseCommit)`。`ensureScopeDS` 是 SQLite upsert，`base_commit=CASE WHEN excluded.base_commit<>'' THEN excluded.base_commit ELSE base_commit END`。

## Goals / Non-Goals

**Goals:**

- 每次 reload 记录基线为 1 次写语句（无前置 SELECT）；语义相同。

**Non-Goals:**

- 不改 `MetaBase`/`SaveMarks`/reload 流程。

## Decisions

- `RecordBase` 直接调用 `ensureScopeDS(scope, "", "", baseCommit)`（保留 `scope == "" || baseCommit == ""` 提前返回）。原逻辑在 `MetaBase != baseCommit` 时才写；若基线未变，新写法仍写一条 upsert（更新 updated_at）。是否可接受？原 `ensureScopeDS` 更新 `updated_at`；重复写相同基线会更新 updated_at，可能影响依赖于 updated_at 的逻辑？搜索 `updated_at` 使用：仅用于展示/排序？检查 `scopes` updated_at 的读取方。
- 替代：把 `ensureScopeDS` 的 `updated_at` 仅在 base_commit 变化时更新？原 `ensureScope(tx...)` 总是更新 updated_at（SaveMarks 每 keypress 也更新）。所以写 updated_at 不影响语义。
- 如担心多余写：保留一条 `INSERT ... ON CONFLICT DO UPDATE SET updated_at=excluded.updated_at, base_commit=CASE...` 的单语句实现即 `ensureScopeDS`。评估写频率：reload 才调用，频率低。接受。
- 测试：记录后 MetaBase 等于 base；不同 base 更新；空 base 不覆盖；不调用 SELECT（`MetaBase`）由调用次数验证（可用 DB 触发器/或记录 SQL 不可行；简单验证 ensureScopeDS 行为 + 去掉 MetaBase 的代码审查）。使用 `db.sql` 可注册自定义函数计数？简化：直接验证语义与 SaveMarks 集成。

## Risks / Trade-offs

- [写入更勤] → reload 频率低且 SQLite WAL 单条写开销小；语义（base_commit 值）等价。
