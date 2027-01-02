# Spec Delta

## ADDED Requirements

### Requirement: comment review 汇总包含书签
`diffwalk comment review` 的输出（text/--json/--jsonl/markdown）SHALL 包含当前派生 scope 的书签汇总：`bookmarks` 对象 `{total, files, stale}`（total=scope 全部书签数，files=有书签的变更文件数，stale=不在变更集或其 diff 锚点不存在的书签数），每个文件条目 SHALL 带 `bookmarks`（该文件书签数）；无书签时各项为 0；text 汇总行输出 `bookmarks: N (M files, K stale)`，每文件行追加 `bookmarks: N`；review MUST 只读且不创建数据库。

#### Scenario: 汇总与每文件计数
- **WHEN** 当前 scope 在 `a.txt` 有 2 个有效书签、`ghost.txt` 有 1 个 stale 书签，运行 `diffwalk comment review --json`
- **THEN** 输出 `bookmarks: {total:3, files:1, stale:1}`，`a.txt` 文件条目 `bookmarks: 2`，text 输出含 `bookmarks: 3 (1 files, 1 stale)`

### Requirement: comment review --check 计入 stale 书签
`diffwalk comment review --check` SHALL 把 stale 书签计入未决项：`check` 对象带 `staleBookmarks`，stale 书签 > 0 时 `ok=false` 并退出 1，text check 行在末尾追加 `, N stale bookmarks`（为 0 时输出与原格式一致）；无 stale 书签时 check 行为不变。

#### Scenario: stale 书签使 check 失败
- **WHEN** 所有文件已 reviewed 且无 open/outdated 评论，但存在 1 条 stale 书签，运行 `diffwalk comment review --check --json`
- **THEN** `check.ok=false`、`check.staleBookmarks=1`，退出 1

### Requirement: comment review --sort bookmarks
`diffwalk comment review --sort bookmarks` SHALL 按文件书签数降序排序（ties 按 path 升序），`--reverse` 反转；markdown 报告汇总段 SHALL 显示书签汇总，文件行显示书签数；completion 的 review `--sort` 枚举包含 `bookmarks`。

#### Scenario: 按书签数排序
- **WHEN** `a.txt` 有 2 个书签、`b.txt` 有 1 个、`c.txt` 无书签，运行 `diffwalk comment review --sort bookmarks --json`
- **THEN** files 顺序为 a.txt、b.txt、c.txt
