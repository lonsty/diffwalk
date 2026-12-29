# Tasks

## 1. 复用当前范围 outdated 快照

- [x] 1.1 在 `internal/ui/comment.go` 实现 `hasLoadedOutdatedSnapshot(scope)`，并在 `internal/ui/diff.go` 的 `loadCmdModeOpt` 中基于 `computeOutdated && opened && m.hasLoadedOutdatedSnapshot(scope)` 决定是否复用快照；复用时不调用 `anchorBlobsFor`/`comment.ComputeOutdated` 并返回 nil outdated。验证：`go test ./internal/ui -run 'Test.*Outdated|TestAsyncReload|TestOpen'` 通过。
- [x] 1.2 新增回归测试（`internal/ui`）：在已 reload 且带评论的模型上打开文件，用 `repo.OnCommand` 统计打开期间 `show` 子进程数为 0，且评论吸附与 reload 快照一致；另测外部改行/新增评论 → reload → 打开文件仍按当前内容判定 active/outdated；再测 store 不可用且有 session-only 评论时打开文件会回退按需计算并正确转为 outdated。验证：新测试通过且其余 `go test ./internal/ui` 无回归。

## 2. 集成校验

- [x] 2.1 运行项目 CI 等价检查：`test -z "$(gofmt -l .)"`、`go vet ./...`、`go vet -tags preview ./...`、`go test -race ./...`、`go build -trimpath ./cmd/diffwalk` 全部通过。
- [x] 2.2 运行 `openspec validate diff-open-reuse-outdated-snapshot --strict` 通过，并确认 spec 场景在测试中均有覆盖。

## Workflow follow-up

- 按个人仓库流程在独立 worktree 中实现、跑 `/code-review`、更新归档并 squash 到 master。
