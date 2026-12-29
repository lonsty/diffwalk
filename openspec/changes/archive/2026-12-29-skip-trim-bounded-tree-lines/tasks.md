# Tasks

## 1. 树页行限宽与跳过二次裁剪

- [x] 1.1 `internal/ui/tree.go`：`renderRow` 构造宽度超限时 `trimWidth`；`treeRootLine` `!statusOK` 分支裁剪；`viewTree` 使用不重复 `trimWidth` 的帧组装（空状态行保证限宽）。
- [x] 1.2 `internal/ui/layout.go`：`scaffoldLines` 共用实现支持跳过逐行 `trimWidth`。

## 2. 回归测试与校验

- [x] 2.1 新增测试对照树页帧输出与逐行 `trimWidth` 的旧组装，覆盖窄宽度、长路径、无状态行、空状态；加 benchmark。
- [x] 2.2 运行项目 CI 等价检查：`test -z "$(gofmt -l .)"`、`go vet ./...`、`go vet -tags preview ./...`、`go test -race ./...`、`go build -trimpath ./cmd/diffwalk` 全部通过。
- [x] 2.3 运行 `openspec validate skip-trim-bounded-tree-lines --strict` 通过。

## Workflow follow-up

- 按个人仓库流程在独立 worktree 中实现、跑 `/code-review`、更新归档并 squash 到 master。
