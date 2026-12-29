# Tasks

## 1. 替换增量宽度读取

- [x] 1.1 在 `internal/ui/tree.go` 的 `renderRow` 目录与文件分支中，用 `b.Width()`（取一次复用）替换全部 `vw(b.String())` 预算读取。
- [x] 1.2 确认渲染输出与旧实现一致，无其它 `vw(b.String())` 调用残留。

## 2. 回归测试与校验

- [x] 2.1 新增 `internal/ui/line_builder_width_test.go`：构造含 PUA 图标、CJK 字符、长文件名、多级目录、状态令牌的树行，在多种终端宽度下对比 `renderRow` 输出的字节与宽度和旧预算实现一致。
- [x] 2.2 运行项目 CI 等价检查：`test -z "$(gofmt -l .)"`、`go vet ./...`、`go vet -tags preview ./...`、`go test -race ./...`、`go build -trimpath ./cmd/diffwalk` 全部通过。
- [x] 2.3 运行 `openspec validate line-builder-width-reuse --strict` 通过。

## Workflow follow-up

- 按个人仓库流程在独立 worktree 中实现、跑 `/code-review`、更新归档并 squash 到 master。
