# Tasks

## 1. 单 Builder 计数与统计

- [x] 1.1 `internal/ui/render.go`：`countNoun` 单 builder 构造。
- [x] 1.2 `internal/comment/comment.go`：`FormatCounts` 单 builder 构造（输出不变）。
- [x] 1.3 `internal/ui/pagespec.go`：树页 `TitleSegs` 统计段与 diff 页 `Tail` 单 builder 拼接，保持字节一致。
- [x] 1.4 新增 `internal/ui/count_noun_stats_test.go` 参考对照测试覆盖边界状态。

## 2. 回归测试与校验

- [x] 2.1 运行项目 CI 等价检查：`test -z "$(gofmt -l .)"`、`go vet ./...`、`go vet -tags preview ./...`、`env -u NO_COLOR go test -race ./...`、`go build -trimpath ./cmd/diffwalk` 全部通过；记录 benchmark 分配前后对比。
- [x] 2.2 运行 `openspec validate count-noun-and-stats-builder --strict` 通过。

## Workflow follow-up

- 按个人仓库流程在独立 worktree 中实现、跑 `/code-review`、更新归档并 squash 到 master。
