# Design

## 词与 span

```go
func diffSearchTerms(q string) [][]rune // queryTerms(q) -> rune slices
func lineSearchSpans(low []rune, terms [][]rune) [][2]int
```

- `lineSearchSpans`：对每个 term 调用 `matchSpans(low, t)`；若任一 term 无匹配返回 nil（AND 语义——注意 `matchSpans` 返回空表示该行不含该词，因此直接返回 nil 即不命中）。全部 term 有匹配时合并 spans（按 start 排序，重叠/相邻合并）。
- `refreshSearch`: `terms := diffSearchTerms(m.searchQuery)`; `if len(terms)==0 { 清空 }`; 遍历 lower 行：`spans := lineSearchSpans(low, terms)`；`len(spans)>0` 即命中并 `m.searchSpans[i]=spans`。
- `highlightLine` 回退：`spans = lineSearchSpans(lowerRune(line), diffSearchTerms(m.searchQuery))`。
- `updateFileSearchHits`: `terms := diffSearchTerms(m.searchQuery)`; `if len(terms)==0 || !ready { clear }`；缓存键 `q := strings.ToLower(strings.TrimSpace(m.searchQuery))`；对每行 `if len(lineSearchSpans([]rune(low), terms)) > 0 { hits++ }`（为避免每行重转 rune，可先用 `matchesQueryTerms` 快速判断再计数——其实 `matchesQueryTerms(low, termsLower)` 即可；保留 `fileSearchLower` 字符串，直接用 `terms := queryTerms(m.searchQuery)` 与 `matchesQueryTerms(low, terms)`；`fileSearchQ` 存 trimmed lower query 以匹配 `searchFallbackAvailable`）。
- `searchFallbackAvailable`: `strings.ToLower(strings.TrimSpace(m.searchQuery))` 与 `m.fileSearchQ` 相等；`fileSearchFallbackEligible`：`strings.TrimSpace(m.searchQuery) == ""` 视为无查询。
- `pagespec` Tail：仅当 `m.searchMode || strings.TrimSpace(m.searchQuery) != ""` 显示搜索段；`no match` 同理用 trim 判定；查询原文照旧显示（保留首尾空格）。`backStep` diff 分支同样 `m.searchMode || strings.TrimSpace(m.searchQuery) != ""`（空白查询不占用 Esc 步骤）。
- `prepareDiffOpenSearch`：空白查询等同无查询 → `clearDiffSearch`。

## 测试

- `diff_search_multiterm_test.go`：
  - 行 `func main() {`、`func other()`、`main only`：查询 `func main` 只命中第一行；`n` 计数 1/1。
  - 高亮：spans 中同时包含 `func` 与 `main` 两个区间；相邻/重叠词（`func fun` → 合并）不产生重复背景标记。
  - 空白查询 `"   "`：refreshSearch 后 hits/spans 为空，tail 不显示搜索段。
  - 整文件回退：diff 无匹配但文件某行同时含两个词 → `fileHits` 正确；只含一个词的行不计数。
  - 单词查询回归等价于旧 matchSpans。
