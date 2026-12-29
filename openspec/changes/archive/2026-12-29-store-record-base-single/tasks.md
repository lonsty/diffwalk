# Tasks

## 1. 单条 upsert 记录基线

- [x] 1.1 修改 `internal/store/store.go` 的 `RecordBase`：去掉 `MetaBase` 前置查询，直接执行幂等 upsert（保留空参数提前返回）。验证：`go test ./internal/store -run 'Test.*Base|Test.*Record'` 通过。
- [x] 1.2 新增回归测试：首次记录/更新基线/空基线不覆盖/重复记录结果一致。验证：新测试通过。

## 2. 集成校验

- [x] 2.1 运行项目 CI 等价检查：`test -z "$(gofmt -l .)"`、`go vet ./...`、`go vet -tags preview ./...`、`go test -race ./...`、`go build -trimpath ./cmd/diffwalk` 全部通过。
- [x] 2.2 运行 `openspec validate store-record-base-single --strict` 通过。

## Workflow follow-up

- 按个人仓库流程在独立 worktree 中实现、跑 `/code-review`、更新归档并 squash 到 master。
