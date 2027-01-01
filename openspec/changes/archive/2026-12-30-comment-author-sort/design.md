# Design: 作者排序

- 公共 helper `commentAuthorSortKey(author string) string`：`strings.ToLower(strings.TrimSpace(author))`，空串返回 `"unknown"`（与 `summaryAuthorKey` 保持一致的显示词，但比较用小写）。
- `sortCommentEntriesBy` `case "author"`：比较 `commentAuthorSortKey(it.c.RootAuthor())`，相等时 `commentPathLess`。
- `summary`：`cliPathCounts` 不新增 JSON 字段；排序时对每行从过滤后的 comments 计算最小作者排序键（`summaryPathAuthor[path]`），或简单地在 `cliPathCounts` 加不导出的 `authorKey` 字段在聚合时取最小。`sortSummaryPaths` `case "author"` 按 `authorKey` 升序、并列 `Path` 升序；`--by-author` 时聚合行的 `authorKey` 即作者本身。
- TUI：`commentsSort` 增加 `commentsSortAuthor`（放在 replies 后或前？放在 replies 后，`o` 循环 path→status→updated→unresolved→open→outdated→replies→author），label `"author"`；比较 `commentAuthorSortKey(row.c.RootAuthor())`；keymap Long 文案更新；README 由生成器刷新。
