# Tasks

## 1. 状态区宽度复用

- [x] 1.1 `internal/ui/style.go`：`simpleWidthRune` 增加 0xF0000..0xFFFFD 补充私用区；新增 `zoneWidthSimple` 与 `lineBuilder.rightAlignWidth`。
- [x] 1.2 `internal/ui/tree.go`：`renderRow` 整区/截断宽度复用 `zoneWidthSimple`，右对齐用 `rightAlignWidth`，裁剪后按 `widthOf` 更新宽度。

## 2. 回归测试与校验

- [x] 2.1 新增 `internal/ui/zone_width_test.go`：保留旧 `renderRow` 参考实现逐字节对照多宽度/主题/图标/hover/选中；`TestZoneWidthSimpleMatchesVW` 覆盖 U+F0189 与回退输入。
- [x] 2.2 运行项目 CI 等价检查：`test -z "$(gofmt -l .)"`、`go vet ./...`、`go vet -tags preview ./...`、`go test -race ./...`、`go build -trimpath ./cmd/diffwalk` 全部通过。
- [x] 2.3 运行 `openspec validate render-row-status-zone-tokens --strict` 通过。

## Workflow follow-up

- 按个人仓库流程在独立 worktree 中实现、跑 `/code-review`、更新归档并 squash 到 master。
