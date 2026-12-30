# Tasks

## 1. 重构为可测试函数

- [x] 1.1 `cmd/diffwalk/main.go`：`debugDiff` 改为薄包装，新增 `runDebugDiff(args, stdout, stderr, getwd, discover) int`，输出与退出码保持，错误改写到传出的 stderr；更新 `--help` diagnostics 说明（如需）。
- [x] 1.2 新增 `cmd/diffwalk/main_test.go` 覆盖仓库内输出（low-attention/重命名）、three-dot、未知 compare、缺失 base、仓库外、`DIFFWALK_BASE`。

## 2. 校验

- [x] 2.1 运行项目 CI 等价检查：`test -z "$(gofmt -l .)"`、`go vet ./...`、`go vet -tags preview ./...`、`env -u NO_COLOR go test -race ./...`、`go build -trimpath ./cmd/diffwalk` 全部通过。
- [x] 2.2 运行 `openspec validate debug-diff-tests --strict` 通过。

## Workflow follow-up

- 按个人仓库流程在独立 worktree 中实现、跑 `/code-review`、更新归档并 squash 到 master。
