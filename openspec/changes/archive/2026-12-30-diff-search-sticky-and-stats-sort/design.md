# Design: diff-search-sticky-and-stats-sort

## Decisions

1. 搜索保持（`internal/ui/diff.go`）：
   - `openDiff` 里已有 `m.clearDiffSearch()` 改为保留查询的 `m.prepareDiffOpenSearch()`：若 `searchQuery` 非空（已用 Enter 提交并退出输入态），保留 `searchQuery`/`searchCursor`，清空 `searchHits`/`searchSpans` 与整文件缓存（新文件需重新读取），`m.searchMode = false`；查询为空时等价 `clearDiffSearch`。搜索输入框激活时 `J`/`K` 作为可打印字符输入查询（既有文本输入语义不变）。
   - `closeDiff`、`diffReload`、`diffStartSearch`、`diffCompare` 保持清空行为（`clearDiffSearch`）；`diffFullKey` 保留查询并在新视图重算（既有行为）。
   - `applyDiffLoaded` 已有的 `refreshSearch(true)` 会在新文件上重算命中并滚动到第一处；`refreshFileSearch` 同样会重新读整文件（因为 key 变化）。
   - 注意 `openDiff` 中 `m.clearDiffSearch()` 当前也清 whole-file 缓存，保留查询时需清 `fileSearch*` 缓存但保留 `searchQuery`。
2. `stats --sort`（`cmd/diffwalk/stats.go`）：
   - `statsCLI.run` 的 value flags 增加 `sort`，bool flags 增加 `reverse`；`statsSortKeys = []string{"path","files","added","deleted"}`，空值默认 path，未知值 `unknown --sort %q (use path, files, added, deleted)` 退出 2。
   - `buildStatsResult` 保持按目录名排序（JSON `dirs` 仍为 path 升序，除非 `--sort` 指定？决定：`--sort` 应用于两者，文本与 JSON 一致）；实现 `sortStatsDirs(list, key, reverse)` 于 `buildStatsResult` 之后在 `run` 中调用（对 `res.Dirs` 指针内容排序），默认 key=path 且 reverse=false 等价原行为。
   - JSON 对象增加 `"sort"`? 不增加（保持既有 JSON 字段稳定）；仅在给出非默认 sort 时文本/JSON 顺序变化。
   - `renderStatsText` 不变（按 res.Dirs 顺序渲染）。测试覆盖四种 key 与 reverse、未知值退出 2、无 by-dir 合法。
3. README/completion：`stats --sort(path|files|added|deleted)`、`--reverse` 加入 bash/zsh/fish 与 README 命令行和说明。

## Risks

- 搜索保持可能与“打开新文件从顶部开始”的预期冲突：无查询时行为不变；有查询时滚动到首命中（与搜索时一致）。
- 现有测试 `TestDiffSearchFallback*` 中断言 `openDiff`/Esc 清空的行为需核对；`openDiffPath` 在树页打开时 `closeDiff` 已清空。
