# Design

## Context

`SaveMarks(scope, mode, kind, baseCommit, reviewed, removed, files, fps)`：事务内 `ensureScope`，删 `removed`，然后 `INSERT ... ON CONFLICT DO UPDATE` 遍历 `files` 中 `reviewed[p]` 的路径。调用方（`model.persist`）已做指纹缓存，但库层每次都写全部 reviewed 路径。

## Goals / Non-Goals

**Goals:**

- 库层只写实际变化的路径（新增/指纹变更/删除），减写放大。
- 结果与旧实现等价，不破坏并发写入（只触碰涉及路径）。

**Non-Goals:**

- 不改 schema、不改调用方指纹逻辑。

## Decisions

- 事务内先查 `SELECT path, fingerprint FROM marks WHERE repo_key=? AND scope_key=?` 得到现有 rows（同 `LoadMarks`），然后在遍历 `files` 时仅当 `reviewed[p]` 且（不在现有 map 或 `fps[p] != existing[p]`）才 upsert。`removed` 仍照旧 delete（可跳过不存在的）。
- 方案备选：在 `model.persist` 层比对 `savedMarks` 只传变化集合 —— 但 `SaveMarks` 的语义仍会全量写；放库层对所有调用者都生效且保持接口。
- 注意：`ensureScope` 的 `updated_at` 更新保留（每次保存都会触碰 scope 元数据，规模 O(1)）。

## Risks / Trade-offs

- [并发写入同一 scope 其他路径] → 只触碰 changed/removed 路径，与旧设计一致（旧实现也只写 reviewed + removed）。
- [首次保存全量写] → 现有 map 空，全部需写入，行为一致。
