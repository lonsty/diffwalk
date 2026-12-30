# Tasks

## 1. 实现

- [x] 1.1 `internal/ui/style.go`：`lineBuilder.highlighted`/`writeText`/`finish` 单遍高亮；`internal/ui/tree.go` `renderRow`/`buildRow`/`trimTreeRow`。
- [x] 1.2 `internal/ui/tree.go`：`appendStatusTokens` 评论计数/低关注 token 直接按 SGR 前缀构造（去掉 `fg()` 中间字符串）。
- [x] 1.3 `internal/ui/style.go`：`prealloc(width)` 估计经基准验证后保持原值（更小估计增加 mid-row 扩容，回退并记录）。

## 2. 测试与校验

- [x] 2.1 `tree_row_render_bench_test.go`（`TestRenderRowMatchesReference`/`TestCommentCountTokenMatchesReference`/`BenchmarkTreeRow`）；`BenchmarkTreeView` 105→94 allocs、`BenchmarkTreeMove/2000` 114→102 allocs。
- [x] 2.2 CI 等价检查 + `openspec validate tree-row-render-allocs --strict`。

## Workflow follow-up

- worktree → `/code-review` medium → 修正 → spec 同步/归档 → squash push → 清理。
