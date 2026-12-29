# Tasks

## 1. 总仓库数缓存

- [x] 1.1 `repoPickerState` 增加 `totalRepos`，在扫描结果安装时由 `annotateRepos` 返回值赋值；新增 helper 供 `TitleSegs` 取总数（0 且树非空时回退 `repoCount`）。验证：`go test ./internal/ui -run 'Test.*Repo'` 通过。
- [x] 1.2 新增回归测试：标题总数与 `repoCount` 一致（空/多仓库）；过滤后 `M/N` 的 N 正确；重新扫描变更多/少仓库后总数更新。验证：新测试通过。

## 2. 集成校验

- [x] 2.1 运行项目 CI 等价检查：`test -z "$(gofmt -l .)"`、`go vet ./...`、`go vet -tags preview ./...`、`go test -race ./...`、`go build -trimpath ./cmd/diffwalk` 全部通过。
- [x] 2.2 运行 `openspec validate repo-count-annotated --strict` 通过。

## Workflow follow-up

- 按个人仓库流程在独立 worktree 中实现、跑 `/code-review`、更新归档并 squash 到 master。
