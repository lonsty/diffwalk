# Tasks

## 1. hunk 索引复用

- [x] 1.1 在 `internal/ui/diff.go` 增加 `findHunksPlain` 并在 `applyDiffLoaded` 中用 `m.diffPlain` 定位 hunk；`findHunks` 保留兼容行为。验证：`go test ./internal/ui -run 'TestFindHunks|Test.*Hunk'` 通过。
- [x] 1.2 新增回归测试：带 ANSI hunk 行、无 ANSI hunk 行、行内含 @@ 的非标题行，结果与 `findHunks` 一致；加载路径 hunk 索引正确。验证：新测试通过。

## 2. 集成校验

- [x] 2.1 运行项目 CI 等价检查：`test -z "$(gofmt -l .)"`、`go vet ./...`、`go vet -tags preview ./...`、`go test -race ./...`、`go build -trimpath ./cmd/diffwalk` 全部通过。
- [x] 2.2 运行 `openspec validate find-hunks-reuse-plain --strict` 通过。

## Workflow follow-up

- 按个人仓库流程在独立 worktree 中实现、跑 `/code-review`、更新归档并 squash 到 master。
