# Tasks

## 1. 批量读取消息

- [x] 1.1 在 `internal/store/store.go` 实现按范围批量读取消息的 helper，并让 `LoadComments` 使用它装配消息，保留既有评论排序与消息排序。验证：`go test ./internal/store` 通过。
- [x] 1.2 新增回归测试：与逐条读取结果一致（含多条线程、回复顺序、无消息评论），并验证范围重读不随评论数执行 N 条消息查询（可通过自定义 driver/trace 或断言 `messages` 查询次数为常数）。验证：新测试通过。

## 2. 集成校验

- [x] 2.1 运行项目 CI 等价检查：`test -z "$(gofmt -l .)"`、`go vet ./...`、`go vet -tags preview ./...`、`go test -race ./...`、`go build -trimpath ./cmd/diffwalk` 全部通过。
- [x] 2.2 运行 `openspec validate store-load-comments-batch-messages --strict` 通过。

## Workflow follow-up

- 按个人仓库流程在独立 worktree 中实现、跑 `/code-review`、更新归档并 squash 到 master。
