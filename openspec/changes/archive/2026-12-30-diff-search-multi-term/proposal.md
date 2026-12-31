# Proposal: diff 页搜索支持空格分隔多词 AND

## Why

树页/评论总览/仓库/Claude/帮助页的过滤都已升级为空格分隔多词 AND，但 diff 页 `/` 搜索仍是整串子串：`func main` 搜不到 `func main()` 中分散/跨词的匹配场景中区分大小写的多个关键词，也搜不到 `TODO err` 这类“同一行同时含两个词”的查询。本轮把 diff 搜索（含整文件回退计数与高亮）统一为多词 AND：每行必须包含全部词（不区分大小写），高亮每个词的匹配区间并合并。

## What Changes

- `internal/ui/diff.go`：新增 `diffSearchTerms(q string) [][]rune`（复用 `queryTerms` 切词后转 rune）与 `lineSearchSpans(low []rune, terms [][]rune) [][2]int`（每个词 `matchSpans` 后按 start 排序并合并重叠/相邻；任一 empty term 返回 nil）；`refreshSearch` 改为对每行计算 terms + `lineSearchSpans`，非空即命中并缓存 spans；`highlightLine` 的回退分支（无缓存测试模型）同样用多词；`updateFileSearchHits` 改为每行需包含所有词（`matchesQueryTerms` 复用，或 term 循环）计数；`searchFallbackAvailable` / `fileSearchQ` 比较改为 `strings.ToLower(strings.TrimSpace(m.searchQuery))` 与缓存查询一致（`fileSearchQ` 缓存 trimmed lowercase query）。
- 空白查询（仅空格）仍视为无搜索（`refreshSearch` 清空，`fileSearchFallbackEligible` 与 tail 判定用 TrimSpace 后的 query；`highlightLine` 亦然），与其它过滤页一致；`pagespec` tail 显示原查询文本。
- 高亮与命中语义：单词查询与旧 `matchSpans` 完全等价（`matchSpans` 保留）；多词时每行必须同时含所有词才计入 hits；spans 合并相邻/重叠区间；`n/N` 跳转与 `i/n` 计数按行计（不是按匹配次数）。
- `diff-search` keymap 描述、README diff 搜索说明、spec delta（`diff-viewer`）更新。
- 测试：`internal/ui/diff_search_multiterm_test.go`（多词同行命中、不同行各含一个词不计命中、跨词高亮合并、仅空白查询等同无搜索、单词回归、整文件回退计数含全部词、反向词序同结果）；现有 search 测试全量回归。

## Assumptions

- 多词 AND 只改变“行是否命中”与高亮区间；`n/N` 导航仍按命中行循环（与旧行为一致，一行只算一个 hit）。
- `fileHits` 仍为命中行数（每行计 1），不改为词匹配次数。
