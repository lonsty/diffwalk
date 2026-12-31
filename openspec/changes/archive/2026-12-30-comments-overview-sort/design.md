# Design: comments-overview-sort

## Decisions

1. `internal/ui/comments_page.go`：
   - 新类型 `commentsSort int`：`commentsSortPath`（0 默认）/ `commentsSortStatus` / `commentsSortUpdated`；`next(dir int)`、`label()`。
   - `commentsState` 增加 `sort commentsSort`。
   - `commentRows()` 按 `m.commentsPage.sort` 分支排序：path 保持原逻辑；status 先按 `commentStatusRank`（open 0、outdated 1、resolved 2，抽取为 `commentRowStatusRank` 或直接用状态字符串映射），再 path/line/created/id；updated 先 `UpdatedAt` 降序（零时间为最旧），再 path/line/created/id。
   - 新方法 `commentsSortKey(k string)`：`O` 反向、`o` 正向；切换后按当前选中的评论 id 重新定位光标（复用现有行定位方式/或通过 id 查找），并 `syncCommentsViewport()`。
   - `pagespec.go` commentsPage 的 `Hint`：在 `comments-filter` 之后插入 `commentsSortHint(m)`（非默认才显示，默认 `skip: true`）。
2. `internal/ui/keymap.go`：新增条目 `comments-sort`（`o O`，`ctxComments`，`ReadmeKeys: "`o` / `O`"`，Long: "cycle comment sort: path / status / updated (O cycles backwards)"）；页脚用 `commentsSortHint(m)`（同 `treeSortHint`：标签为 path 时 `skip: true`，否则 `hintWithDesc("comments-sort", "sort: "+label)`）插在 `comments-filter` 之后、`comments-resolve` 之前，默认页脚宽度不变。跳转 `commentsOpenSelected` 重建 `commentsState` 时 MUST 保留 `sort`（以及 `filter`/`stateFilter`）；光标找回按 path 与 id 匹配。`updated` 在总览页为新到旧（区别于 CLI `--sort updated` 升序），README 中已注明。
3. README：`UPDATE_README=1` 重新生成 keymap 块；`## Comments overview` 段落补充排序说明。
4. 测试：`comments_page_test.go` 新增排序循环、反向、status/updated 顺序、光标保持与过滤组合。
