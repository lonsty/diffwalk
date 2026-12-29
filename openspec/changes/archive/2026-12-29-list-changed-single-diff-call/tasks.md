# Tasks

## 1. 合并 diff 调用

- [x] 1.1 在 `internal/git/git.go` 的 `ListChanged` 改为单次 `git diff --name-status --numstat -M -z`，解析 name-status 段与 numstat 段；解析异常回退原两次调用。验证：`go test ./internal/git -run 'TestListChanged'` 通过。
- [x] 1.2 新增回归测试：新增/修改/删除/重命名/二进制文件结果与逐项解析一致；`OnCommand` 计数证明 status/numstat 只调用一次 diff（回退场景除外）。验证：新测试通过。

## 2. 集成校验

- [x] 2.1 运行项目 CI 等价检查：`test -z "$(gofmt -l .)"`、`go vet ./...`、`go vet -tags preview ./...`、`go test -race ./...`、`go build -trimpath ./cmd/diffwalk` 全部通过。
- [x] 2.2 运行 `openspec validate list-changed-single-diff-call --strict` 通过。

## Workflow follow-up

- 按个人仓库流程在独立 worktree 中实现、跑 `/code-review`、更新归档并 squash 到 master。
