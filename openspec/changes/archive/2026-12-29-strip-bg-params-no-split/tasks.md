# Tasks

## 1. 单遍 stripBgParams

- [x] 1.1 在 `internal/ui/render.go` 将 `stripBgParams` 改为单遍按字段边界扫描（切片取字段、无 `strings.Split`/`SplitN` 分配），保持原 48/49/38/58/0/默认 语义与推进规则。
- [x] 1.2 确认 `applyBg`/`withHover` 输出不变。

## 2. 回归测试与校验

- [x] 2.1 新增 `internal/ui/strip_bg_params_test.go`：保留旧 Split 参考实现，对照多种参数串断言 `(kept, reset)` 一致；并加 benchmark 记录前后。
- [x] 2.2 运行项目 CI 等价检查：`test -z "$(gofmt -l .)"`、`go vet ./...`、`go vet -tags preview ./...`、`go test -race ./...`、`go build -trimpath ./cmd/diffwalk` 全部通过。
- [x] 2.3 运行 `openspec validate strip-bg-params-no-split --strict` 通过。

## Workflow follow-up

- 按个人仓库流程在独立 worktree 中实现、跑 `/code-review`、更新归档并 squash 到 master。
