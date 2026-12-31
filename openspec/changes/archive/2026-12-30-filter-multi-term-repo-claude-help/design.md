# Design

## claude.Session.MatchQuery

```go
func (s Session) MatchQuery(query string) bool {
    terms := strings.Fields(strings.ToLower(strings.TrimSpace(query)))
    if len(terms) == 0 { return true }
    fields := []string{strings.ToLower(s.CWD), strings.ToLower(ShortHome(s.CWD)), strings.ToLower(s.DisplayName()), strings.ToLower(s.SessionID)}
    for _, t := range terms {
        hit := false
        for _, f := range fields { if f != "" && strings.Contains(f, t) { hit = true; break } }
        if !hit { return false }
    }
    return true
}
```

- 与原实现的等价性：单词查询结果不变（CWD、ShortHome、DisplayName、SessionID 任一 contains）。原逻辑在 CWD 非空且 ShortHome 与 CWD 不同时也匹配 short；新逻辑直接列入 fields（空串跳过避免 `Contains("", t)` 误命中，注意 `strings.Contains("", "")` 不会出现因为 term 非空）。
- 空白查询 true。

## ui 侧

- `repoMatches(n, q)`: `terms := queryTerms(q); if len(terms)==0 { return true }`; 对 lowerCache 的 `rel`/`name`：每个 term 需 `strings.Contains(lf.rel, t) || strings.Contains(lf.name, t)`。
- `renderRepoRow`：`queryMatchSpans(n.Name, m.rps.filter)` 替换 `substringMatchSpans(n.Name, q)`（q 仍 TrimSpace 非空判断）。
- `helpMatch(query, fields...)`：
  ```go
  terms := queryTerms(query)
  if len(terms) == 0 { return true }
  for _, t := range terms { hit := false; for _, f := range fields { if strings.Contains(strings.ToLower(f), t) { hit = true; break } }; if !hit { return false } }
  return true
  ```
  单词语义与旧实现相同（lowercase query，TrimSpace? 旧实现没有 TrimSpace，调用方 `repoStatusLegendFor` trim 了；`helpKeymapLinesFor` trim 了；`helpEntryMatchesLowered` 用 `ql`。为使 `helpMatch` 与旧有 `oldHelpMatches` 测试一致，保留全部行为：`queryTerms` 内部 Fields 会 trim，测试 `oldHelpMatches` 也要同时改为新参考实现，或保留 `helpEntryMatches` 直接调 `helpMatch`）。
- `helpEntryMatchesLowered(i int, lowerQuery string)` 保持单串行为供现有测试（help_search_lower_test.go 对比参考）— 但改为支持多词会破坏该测试参考实现。决定：`helpEntryMatchesLowered` 实现改为 `helpEntryMatchesLoweredTerms(i, queryTerms(lowerQuery))`，并更新 `help_search_lower_test.go` 的参考实现 `oldHelpMatches` 也改为多词参考（显式记录这是行为升级测试），保持 `helpEntryMatches(e, query)` 与之等价。
- `helpKeymapLinesFor`: `terms := queryTerms(query); if len(terms) > 0 && !helpEntryMatchesLoweredTerms(i, terms) { continue }`。
- `repoStatusLegendFor`: `terms := queryTerms(query)`；`if len(terms) > 0 && !helpMatchTerms(terms, r[0], r[1]) { continue }`。
- `renderClaudeRow`: `queryMatchSpans(sess.DisplayName(), s.filter)` 与 `queryMatchSpans(cwd, s.filter)`。
- 帮助空态说明：`"help search is case-insensitive; space-separated terms must all match"`。

## 空态/徽标原查询

Claude 空态已输出 `s.filter` 原值（`"no sessions match \""+s.filter+"\""`），仓库空态同理（检查）；帮助 `helpNoMatchLines(q)` 接收 `strings.TrimSpace(m.helpQuery)`（help.go:14）→ 在 computeHelpLines 调用处传原值但判空用 trim，使引号内保留原查询。检查 help.go:14 `q := strings.TrimSpace(m.helpQuery)` 用于 cache key 与 compute；调整 computeHelpLines 接收原 query，内部 trim 判空，空态显示原值。

## 测试

- `internal/claude/sessions_test.go`（若无则新文件 `match_query_test.go`）：多词 AND、跨字段、大小写、空白、未命中。
- `internal/ui/filter_multi_term_misc_test.go`：`repoMatches` 多词（go proj1、mine diffwalk、未命中、空白查询）；repo picker `/` 输入多词后的 rows 与高亮、空态；Claude picker 多词过滤、高亮、空态；帮助页多词（tree sort 命中 tree-sort 条目；repo legend 多词）；无匹配文案；单词回归。
- 更新 `help_search_lower_test.go` 参考实现（oldHelpMatches）为多词参考；`repo_filter_cache_test.go` 查询列表加 "go r1"、"go sub"。
