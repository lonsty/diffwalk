# Design

## 共享词解析

```go
func queryTerms(q string) []string // trim, split on whitespace, lowercase, dedupe, keep order
func matchesQueryTerms(text string, terms []string) bool // all terms substring of text (text already lowercased by caller or lower here)
```

- `queryTerms("")` / 仅空白 -> nil。
- `matchesQueryTerms` 假定 `text` 已小写（评论过滤处对拼接文本 lower 一次），不重复分配；内部 `strings.Contains(text, term)`。
- 单词查询 `queryTerms("alpha") == ["alpha"]` → 与旧的 `strings.Contains(lower, q)` 完全等价。

## 评论总览

`commentRowMatches(row, q)`：

```go
terms := queryTerms(q)
if len(terms) == 0 { return true }
path := strings.ToLower(row.path)
summary := strings.ToLower(commentRowSummary(row.c))
author := strings.ToLower(row.c.RootAuthor())
for _, t := range terms {
    if !strings.Contains(path, t) && !strings.Contains(summary, t) && !strings.Contains(author, t) { return false }
}
return true
```

注释说明：每个词至少命中 path/summary/author 之一；不同词可命中不同字段（AND across terms）。

## 树过滤

`rebuild()`：`terms := queryTerms(m.filter)`；`keep` 中 `if len(terms) > 0 { lp := lowerPaths[f.Path]; for _, t := range terms { if !strings.Contains(lp, t) { return false } } }`。

## 高亮

```go
func queryMatchSpans(s, q string) [][2]int {
    var spans [][2]int
    for _, t := range queryTerms(q) {
        spans = append(spans, substringMatchSpans(s, t)...)
    }
    sort by start; merge overlapping or adjacent (b[0] <= a[1] -> a[1] = max(a[1], b[1]))
    return spans
}
```

- 单词查询结果与 `substringMatchSpans(s, q)` 一致（lowercase trimmed q; 若原 q 有前后空白，旧实现把空白算进子串——评论/树查询在调用处均已 TrimSpace，picker 不走本函数）。
- 在 `renderCommentRow`、树目录名、树文件名中 `substringMatchSpans(x, m.filter)` 换为 `queryMatchSpans(x, m.filter)`。
- `substringMatchSpans` 的 all-or-nothing 保护（逃逸序列、grapheme 切割）对每个词分别生效；合并后的 span 仍合法（已通过单个词的保护）。

## 测试

- `filter_terms_test.go`：`queryTerms`（空、空白、大小写、重复、多空白）；`matchesQueryTerms`；`queryMatchSpans`（单等价、多词、重叠合并、相邻合并、乱序词、无匹配、CJK）。
- `comments_multiterm_test.go`：构造 3 条评论，`a.txt claude`、`b fix`、跨字段 AND、仅空白查询等于无过滤、state filter 组合、无匹配空态文案原查询、高亮包含多词强调。
- `tree_filter_test.go` 增加同目录多文件 + `alpha file` 多词过滤与高亮、大小写混合。
