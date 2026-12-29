# Proposal: 保存 reviewed 标记跳过未变化行写入

## Why

`DB.SaveMarks`（`internal/store/store.go`）每次切换 reviewed 标记都在事务中对该 scope 下所有 reviewed 路径执行 upsert：即使绝大多数路径的标记与指纹从未变化，仍逐条 `Exec`（每条都是一次 SQLite 写语句）。review 文件多时，每按一次空格就重写全部已读标记，放大写入与锁竞争。成熟实现（如 git index 增量刷新、lazygit 只写变更文件）只为实际变化的条目写库。

## What Changes

- `SaveMarks` 在事务开始前读取该 scope 现有 marks，只对 `reviewed` 中新增或指纹变化（或原来不存在的）路径执行 upsert；仍删除 `removed` 中的路径；`ensureScope` 元数据更新保留。
- 结果状态与旧实现一致：保存完成后库内该 scope 的 marks 与 `reviewed` 集合及指纹一致，未被提及的并发路径保持不动。

## Capabilities

### New Capabilities

（无）

### Modified Capabilities

- `comment-storage`: reviewed 标记持久化只写实际变化的路径，避免每次按键重写全部已读标记。
