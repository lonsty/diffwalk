# Tasks

## 1. 替换 itoa

- [x] 1.1 在 `internal/ui/render.go` 将 `itoa` 改为 `strconv.Itoa(n)`，确认 `fmt` 导入仍被 `countNoun` 等使用或清理未用导入。

## 2. 回归测试与校验

- [x] 2.1 新增测试对照 `itoa` 与 `fmt.Sprint` 在 0、负数、正数、边界值上输出一致。
- [x] 2.2 运行项目 CI 等价检查：`test -z "$(gofmt -l .)"`、`go vet ./...`、`go vet -tags preview ./...`、`go test -race ./...`、`go build -trimpath ./cmd/diffwalk` 全部通过。
- [x] 2.3 运行 `openspec validate itoa-avoid-fmt --strict` 通过。

## Workflow follow-up

- 按个人仓库流程在独立 worktree 中实现、跑 `/code-review`、更新归档并 squash 到 master。
