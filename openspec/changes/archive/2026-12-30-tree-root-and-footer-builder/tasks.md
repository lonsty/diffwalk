# Tasks

## 1. 根行与页脚单 Builder

- [x] 1.1 `internal/ui/tree.go`：`treeRootLine` 单 builder 写入项目名/分支/状态并保留 `trimWidth`/`fill` 语义。
- [x] 1.2 `internal/ui/layout.go`：`footerLineMode` 最终内容拼接改为单 builder 预分配写入，裁剪/宽度规则不变。
- [x] 1.3 新增 `internal/ui/tree_root_footer_builder_test.go` 参考对照测试与 `BenchmarkFooterLine`（含旧实现对照）。

## 2. 回归测试与校验

- [x] 2.1 运行项目 CI 等价检查：`test -z "$(gofmt -l .)"`、`go vet ./...`、`go vet -tags preview ./...`、`go test -race ./...`、`go build -trimpath ./cmd/diffwalk` 全部通过；记录 `BenchmarkTreeView` 分配前后对比。
- [x] 2.2 运行 `openspec validate tree-root-and-footer-builder --strict` 通过。

## Workflow follow-up

- 按个人仓库流程在独立 worktree 中实现、跑 `/code-review`、更新归档并 squash 到 master。
