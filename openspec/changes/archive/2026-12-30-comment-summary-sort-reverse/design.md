# Design

- `cliSummarySortKeys = []string{"path", "total", "open", "resolved", "outdated", "updated"}`。
- `sortSummaryPaths(paths []cliPathCounts, key string, reverse bool)`：
  - helper `lessBy(countA, countB int, pathA, pathB string) bool`：计数不等时大者在前，否则 path 升序；
  - total/open/resolved/outdated 各分支用对应字段；updated 比较 LatestUpdated（After 为前）；path 默认 path 升序；
  - 排序后用通用反转循环（与 reverseCommentEntries 相同）翻转。
- `cmdSummary`：parseFlagsMulti boolFlags 加 `"reverse"`；`sortSummaryPaths(paths, sortKey, pf.bools["reverse"])`。
- 确保文本循环、`--json` 的 Paths、`--jsonl` 的逐行都使用同一排好序的 paths 切片（当前已是）。
- completion.go `"summary"` 的 subFlags `--sort(path|total|updated)` 改为 `--sort(path|total|open|resolved|outdated|updated)` 并加 `--reverse`；bash/zsh/fish 生成逻辑基于 `flagWords` 自动展开值提示，检查是否已有 `(a|b)` 解析。
- usage：`commentUsage` 第 28 行 summary 行加 `[--reverse]` 和新 sort 值；说明段补一句“summary --sort ... --reverse flips”。
- README：Comment CLI summary 用法行与说明更新。

## 测试

`comment_summary_sort_test.go`：
- 构造仓库（复用 newCLIRepo/seedComment + store 直接设置 resolved/outdated/updated 时间）：
  - a.txt: 2 open（最近 updated）
  - b.txt: 3 resolved
  - c.txt: 2 open + 1 outdated
- 断言：
  - `--sort total` → 顺序按总数；`--sort open` → c(2)/a(2) 并列 path a<c → a,c,b；`--sort resolved` → b 第一；`--sort outdated` → c 第一；`--sort updated` → a 第一（最新）；
  - 每个键配 `--reverse` 为反转；
  - json 的 paths 数组与 jsonl 行与文本行同序；
  - 未知 `--sort nope` 退出 2；`--reverse` 与过滤 `--status open` 组合。
