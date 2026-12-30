# Tasks

## 1. 状态段与 picker 行单 Builder

- [x] 1.1 `internal/ui/repo_picker.go`、`internal/ui/tree.go`：`repoStatusSegments`/`treeStatusSegments` 单 builder。
- [x] 1.2 `internal/ui/picker.go`：分支行、提交行、列头与过滤计数改单 builder，抽出可测 helper 保持 view 输出不变。
- [x] 1.3 新增 `internal/ui/picker_status_row_builders_test.go` 参考对照测试与 benchmark。

## 2. 回归测试与校验

- [x] 2.1 运行项目 CI 等价检查：`test -z "$(gofmt -l .)"`、`go vet ./...`、`go vet -tags preview ./...`、`env -u NO_COLOR go test -race ./...`、`go build -trimpath ./cmd/diffwalk` 全部通过。
- [x] 2.2 运行 `openspec validate picker-status-row-builders --strict` 通过。

## Workflow follow-up

- 按个人仓库流程在独立 worktree 中实现、跑 `/code-review`、更新归档并 squash 到 master。
