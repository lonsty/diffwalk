# Tasks

## 1. 实现 --dry-run

- [x] 1.1 `cmd/diffwalk/comment.go`：`cliBulkResult` 增加 `DryRun`；`writeBulkJSONMode`；`cmdResolve`/`cmdResolveAll` 接入 `--dry-run`（显式 ID 用 `GetComment` 校验存在，`--all` 跳过 `SetResolvedMany`），文本将来时输出；更新 `commentUsage`。
- [x] 1.2 更新 README `Comment CLI` 命令行块与说明 bullet。

## 2. 测试与校验

- [x] 2.1 `cmd/diffwalk/comment_test.go` 新增 `TestCommentCLIBulkDryRun` 覆盖 `--all` 文本/JSON、过滤、空匹配、显式 ID 与缺失 ID、正常模式 JSON 无 `dryRun`、不修改数据库/updatedAt。
- [x] 2.2 运行项目 CI 等价检查：`test -z "$(gofmt -l .)"`、`go vet ./...`、`go vet -tags preview ./...`、`env -u NO_COLOR go test -race ./...`、`go build -trimpath ./cmd/diffwalk` 全部通过。
- [x] 2.3 运行 `openspec validate comment-cli-bulk-dry-run --strict` 通过。

## Workflow follow-up

- 按个人仓库流程在独立 worktree 中实现、跑 `/code-review`、更新归档并 squash 到 master。
