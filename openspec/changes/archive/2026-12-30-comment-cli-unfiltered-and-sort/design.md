# Design

## 共享排序

`sortCommentEntries(items []commentEntry)` 保持默认（path → line → CreatedAt → ID），委托给
`sortCommentEntriesBy(items, "path", nil, false)`。新增：

```go
func cliSortKey(raw string, allowed []string) (string, error) // 空值取 allowed[0]；trim + 小写匹配；未知值报错
func sortCommentEntriesBy(items []commentEntry, key string, outdated map[string]map[string]bool, known bool)
func reverseCommentEntries(items []commentEntry)
```

- `path`：现状比较器（path → line → CreatedAt → ID），也是其他 key 的最终 tie-breaker；
- `line`：line → path → CreatedAt → ID；
- `created`：CreatedAt → path → line → ID；
- `updated`：UpdatedAt → path → line → ID；
- `status`：状态等级 open(0) < outdated(1) < resolved(2) → path → line → CreatedAt → ID。
  `outdated` 只有 `known` 为真时才参与（与 `--status` 一致）。
`--reverse` 在排序后用 `reverseCommentEntries` 翻转（文本与 JSON 同一 slice）。

## list

`parseFlagsMulti(args, []string{"scope","base","head","compare","sort"}, []string{"json","count","reverse"}, []string{"status","path","author","text"})`。
`sortKey` 校验：未给默认 `path`；给空值由 parseFlags 拒绝（`flag --sort needs a value`）；`trim/lower` 后匹配；未知值 `unknown --sort %q (use path, line, created, updated, status)` exit 2。
`--sort status` 需要 outdated 状态已知（派生 scope）：显式 `--scope` 时与 `--status` 一样以 exit 1 失败并提示去掉 `--scope`。
`list` 的 `--count` 仍只计数（不排序）。

## summary

`summary` 只加 `--sort`（`path` 默认 / `total` / `updated`），不加 `--reverse`。
`updated` 取该路径**过滤后**（`--status`/`--path`/`--author`/`--text` 之后）计数的评论的 `UpdatedAt` 最大值降序，同值按 path 升序；`total` 按计数降序，同值按 path 升序。最新更新时间在计数循环中收集到 `cliPathCounts.LatestUpdated`（`json:"-"`）。

## 文档/测试

usage/README/spec 增补选项说明。测试构造多文件多状态评论，断言各 key 的顺序、reverse、JSON 数组顺序与文本顺序一致、大小写无关 sort、显式 scope 下 `--sort status` 报错、`summary --status open --sort updated` 只看过滤后的评论，以及错误码。
