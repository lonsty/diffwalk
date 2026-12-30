# Tasks

## 1. 单 Builder 写 chrome

- [x] 1.1 `internal/ui/layout.go`：实现 `keyHint`/`modeBadge`、`pageTitle`/`fitPageTitle`、`chipSpanParts`/`headerChips` 及 `writeFg`/`writeChipInsideStyled`/`writeChipSuffix` 的单 builder 写入（`hintGroup` 保持 `strings.Join`），保持字节一致。
- [x] 1.2 新增对照测试 `internal/ui/chrome_render_single_builder_test.go` 覆盖主题/图标/宽度/hover/MR-range/WT/pinned/编辑状态；验证现有布局与 hover 测试通过。

## 2. 回归测试与校验

- [x] 2.1 运行项目 CI 等价检查：`test -z "$(gofmt -l .)"`、`go vet ./...`、`go vet -tags preview ./...`、`go test -race ./...`、`go build -trimpath ./cmd/diffwalk` 全部通过；记录 `BenchmarkTreeView` 前后分配对比。
- [x] 2.2 运行 `openspec validate chrome-render-single-builder --strict` 通过。

## Workflow follow-up

- 按个人仓库流程在独立 worktree 中实现、跑 `/code-review`、更新归档并 squash 到 master。
