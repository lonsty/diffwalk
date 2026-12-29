# Tasks

## 1. 增量写 marks

- [x] 1.1 在 `internal/store/store.go` 的 `SaveMarks` 事务内读取当前 scope marks，仅对新增/指纹变化路径 upsert、对 removed 路径 delete。验证：`go test ./internal/store` 通过。
- [x] 1.2 新增回归测试：重复保存相同 reviewed 集合不重复写（可通过数据库 trigger/计数或查询耗时/写行数验证——可用 SQLite `total_changes()` 或自定义 SQL 触发器计数）；指纹变化更新；取消标记删除；并发未提及路径保持。验证：新测试通过。

## 2. 集成校验

- [x] 2.1 运行项目 CI 等价检查：`test -z "$(gofmt -l .)"`、`go vet ./...`、`go vet -tags preview ./...`、`go test -race ./...`、`go build -trimpath ./cmd/diffwalk` 全部通过。
- [x] 2.2 运行 `openspec validate store-marks-skip-unchanged --strict` 通过。

## Workflow follow-up

- 按个人仓库流程在独立 worktree 中实现、跑 `/code-review`、更新归档并 squash 到 master。
