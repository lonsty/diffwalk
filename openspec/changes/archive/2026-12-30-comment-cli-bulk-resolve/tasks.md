# Tasks

## 1. 批量 resolve/reopen

- [x] 1.1 `internal/store/store.go`：新增 `SetResolvedMany`（单事务原子、缺失回滚、更新 scope updated_at）。
- [x] 1.2 `cmd/diffwalk/comment.go`：`cmdResolve` 支持多 ID/逗号、`--all`（open/resolved 三类型筛选、范围推导要求、互斥校验、`--json` 输出 `{action,scope,ids,count}`）；更新 `commentUsage`。
- [x] 1.3 `README.md` Comment CLI 用法与说明补充多 ID 与 `--all`；`internal/store/store_test.go` 与 `cmd/diffwalk/comment_test.go` 覆盖原子回滚、多 ID、`--all` 文本/JSON、互斥、空范围、未知 outdated。

## 2. 回归测试与校验

- [x] 2.1 运行项目 CI 等价检查：`test -z "$(gofmt -l .)"`、`go vet ./...`、`go vet -tags preview ./...`、`env -u NO_COLOR go test -race ./...`、`go build -trimpath ./cmd/diffwalk` 全部通过。
- [x] 2.2 运行 `openspec validate comment-cli-bulk-resolve --strict` 通过。

## Workflow follow-up

- 按个人仓库流程在独立 worktree 中实现、跑 `/code-review`、更新归档并 squash 到 master。
