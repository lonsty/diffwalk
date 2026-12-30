# Tasks

## 1. 实现 --include-resolved 与跳过提示

- [x] 1.1 `internal/comment/export.go`：新增 `FormatOptions`/`FormatWithOptions`，`Format` 委托保持逐字节一致；`IncludeResolved` 时包含 resolved 线程。
- [x] 1.2 `cmd/diffwalk/comment.go`：`export` 解析 `--include-resolved`；`exportSelection` 与 `cmdExport` 接入选择/渲染；resolved-only 跳过时输出 stderr 提示；更新 `commentUsage`。
- [x] 1.3 更新 README `Comment CLI` export 行与说明 bullet。

## 2. 测试与校验

- [x] 2.1 `internal/comment/export_test.go` 新增 `FormatWithOptions` 默认等价与 `IncludeResolved` 行为测试。
- [x] 2.2 `cmd/diffwalk/comment_test.go` 新增 `TestCommentCLIExportIncludeResolved` 覆盖默认/包含/JSON/--out/--status 组合/跳过提示/stderr 条件。
- [x] 2.3 运行项目 CI 等价检查：`test -z "$(gofmt -l .)"`、`go vet ./...`、`go vet -tags preview ./...`、`env -u NO_COLOR go test -race ./...`、`go build -trimpath ./cmd/diffwalk` 全部通过。
- [x] 2.4 运行 `openspec validate comment-cli-export-include-resolved --strict` 通过。

## Workflow follow-up

- 按个人仓库流程在独立 worktree 中实现、跑 `/code-review`、更新归档并 squash 到 master。
