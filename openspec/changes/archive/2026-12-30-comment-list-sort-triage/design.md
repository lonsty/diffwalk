# Design: list --sort unresolved/open/outdated

## 决策

- `cliSortKeys = []string{"path", "line", "created", "updated", "status", "replies", "unresolved", "open", "outdated"}`；未知值错误列表自动列出全部。
- `sortCommentEntriesBy`：
  - `unresolved`：rank = 0 当 `!c.Resolved`（open/outdated 均未解决），resolved 为 1；不需要 outdated。
  - `open`：rank = 0 当 `!c.Resolved && !outdated`，否则 1；需要 known。
  - `outdated`：rank = 0 当 `known && outdated[path][id]`，否则 1；需要 known。
  - 各分支 tie-break 均 `commentPathLess`。
- 需要在 outdated 未知时报错的键从 `status` 扩为 `status`/`open`/`outdated`：检查 `cmdList` 中现有 `(len(statusFilter)>0 || sortKey == "status") && !known` 分支，改为 helper `listSortNeedsOutdated(sortKey)`，错误文案列出 `--sort status/open/outdated`（保持原有 `--sort status` 子串兼容旧测试：查现有测试期望的文案后再定）。
- completion 与 usage/README 同步。
