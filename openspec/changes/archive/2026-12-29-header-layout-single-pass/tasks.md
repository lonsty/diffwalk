# Tasks

## 1. 页眉布局复用宽度

- [x] 1.1 `internal/ui/quickpick.go`：`computeHeaderFor` 复用 quick 块/sep/right 宽度计算 `hl.start`，不再对 `rightBlock` 整块重扫；`renderQuickSegs` 改为单 `strings.Builder`。
- [x] 1.2 保持 `headerLayout` 字段与所有调用者语义不变。

## 2. 回归测试与校验

- [x] 2.1 新增 `internal/ui/header_layout_test.go`：保留旧 `computeHeaderFor`/`renderQuickSegs` 参考实现，覆盖多宽度/主题/hover/编辑态/CJK 标签断言 `headerLayout` 与 `renderHeaderWithTitle` 输出逐字节一致；加 benchmark。
- [x] 2.2 运行项目 CI 等价检查：`test -z "$(gofmt -l .)"`、`go vet ./...`、`go vet -tags preview ./...`、`go test -race ./...`、`go build -trimpath ./cmd/diffwalk` 全部通过。
- [x] 2.3 运行 `openspec validate header-layout-single-pass --strict` 通过。

## Workflow follow-up

- 按个人仓库流程在独立 worktree 中实现、跑 `/code-review`、更新归档并 squash 到 master。
