# Proposal: 评论总览 / 过滤支持多词 AND 查询与匹配高亮

## Why

评论总览的 `/` 过滤目前只把整条查询当作一个子串，输入 `a.txt claude` 或 `fix renderer` 永远无匹配；成熟列表过滤（fzf、lazygit 搜索、ripgrep 式查询）把空格分隔的词视为 AND 条件，能同时按路径 + 作者 + 关键词收窄。另外评论总览的高亮只对单条整串 `substringMatchSpans`，多词时高亮位置也对不上。本轮把树路径过滤、评论总览过滤改为**空格分隔的多词 AND 匹配**（每个词仍是大小写不敏感子串），并让匹配高亮按每个词分别标记；`/` 查询为空或仅空白时行为不变。

## What Changes

- 新增共享解析 `queryTerms(q string) []string`：把查询按空白切分为小写词，去重、去空；空查询返回 nil。新增 `matchesQueryTerms(text string, terms []string) bool`：每个词都必须作为子串出现（AND）。
- 评论总览 `commentRowMatches(row, q)`：按 `queryTerms(q)` 对 `commentRowLabel(row)`（path:line，已有）/root 摘要/root 作者分别取并集文本，每个词必须能在 path、summary、author 中至少一处匹配（AND across terms, OR across fields）。即 `a.txt fix` 要求 path 匹配 a.txt 且 fix 出现在路径/摘要/作者之一。
- 树路径过滤 `rebuild()`：`m.filter` 按 `queryTerms` 匹配 `m.lowerPaths[f.Path]`，每词都需出现；空查询不变；缓存 `lowerPaths` 继续复用。
- 高亮：新增 `queryMatchSpans(text, q string) [][2]int`，对每个词调用 `substringMatchSpans` 并合并重叠/相邻 span（排序后合并）；评论总览行渲染与树目录/文件名高亮改用 `queryMatchSpans`（单词语义与原 `substringMatchSpans` 等价；原 `TestPickerHighlightUsesRawFilterQuery` 的 picker 走 fuzzy，不改）。无匹配文本/多词不命中时不加强调。
- 无匹配提示文案保持显示原查询（`no comments match "<q>"`、`no files match "<q>"`）；badge 仍显示 `filter <query>`。
- 测试：`internal/ui/filter_terms_test.go`（queryTerms、matches 多词 AND、Dedupe、queryMatchSpans 合并/重叠/单词等价/多词高亮）、`internal/ui/comments_multiterm_test.go`（评论总览多词过滤可见行与高亮、`a.txt claude`、无匹配、状态过滤组合）、`tree_filter_test.go` 增加多词路径过滤与高亮回归。
- README Keys/过滤说明、spec delta（`terminal-ui`）更新。

## Assumptions

- 多词只对树路径过滤与评论总览 `/` 过滤生效；ref picker 仍为 fuzzy，仓库/Claude/帮助过滤保持单串子串（它们不涉及高亮或已用子树集合语义），本轮不改。
- 查询不区分大小写；引号不是语法，含空格的文件名需改用 URL 编码或用路径唯一子串匹配（文档注明）。
