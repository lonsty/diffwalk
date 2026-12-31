# Design: resolve/reopen --stdin --dry-run

## 决策

- `--dry-run` 在 cmdResolveBatch 中：`openRepoDBReadOnly()`，逐行 `db.GetComment(row.ID)`（缺失报 `line N: comment %q not found in this repository` 退出 1），收集原评论，不写库。
- 文本动词与 `cmdResolve` 单条 dry-run 一致：`bulkVerb("resolved"|"reopened", true)` → `would be resolved` / `would be reopened`，行格式 `<id> <verb> by <actor.Name>`。
- `--json` 使用 `encodeCLICommentsScoped`（outdated 与 show 一致）。
- 无数据库时只读打开得到 nil 句柄，第一行 id 查询即失败，与真实模式一致。
