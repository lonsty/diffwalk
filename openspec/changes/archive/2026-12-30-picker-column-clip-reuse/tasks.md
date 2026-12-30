# Tasks

## 1. fillClip 单次测量

- [x] 1.1 `internal/ui/style.go`：新增 `fillClip(s,width)`；`internal/ui/picker.go` 的行/列头/`padColumn` 调用点改用 `fillClip`。
- [x] 1.2 新增 `internal/ui/fill_clip_test.go` 参考对照测试（多输入/宽度）与 `BenchmarkFillClip`/`BenchmarkRefFillClip`。

## 2. 回归测试与校验

- [x] 2.1 运行项目 CI 等价检查：`test -z "$(gofmt -l .)"`、`go vet ./...`、`go vet -tags preview ./...`、`env -u NO_COLOR go test -race ./...`、`go build -trimpath ./cmd/diffwalk` 全部通过。
- [x] 2.2 运行 `openspec validate picker-column-clip-reuse --strict` 通过。

## Workflow follow-up

- 按个人仓库流程在独立 worktree 中实现、跑 `/code-review`、更新归档并 squash 到 master。
