# Tasks

## 1. 实现 hint 单一 builder

- [x] 1.1 `internal/ui/layout.go`：`hintItem`（`hint`/`hintWithDesc`/`hintRawText`）与 `hintGroupItems`。
- [x] 1.2 全量替换 `hintGroup(m.hintFor(...))` 调用点（pagespec/model/diff/help/picker 等）。
- [x] 1.3 保留 `keyHint`/`hintFor`/`hintDescFor`/`hintGroup` 作为参考实现与兼容。

## 2. 测试与校验

- [x] 2.1 `internal/ui/hint_builder_test.go`：`TestHintGroupItemsMatchesReference` 与 `TestPageHintsByteStable` 逐字节比对旧 `hintGroup(hintFor/hintDescFor)` 参考（dark/light/mono，各页默认/过滤/搜索/编辑器/outdated/pre-attach/header 编辑状态）与基准。
- [x] 2.2 CI 等价检查 + 性能基准对比（`BenchmarkTreeView`/`BenchmarkViewDiff` 分配对象数）。
- [x] 2.3 `openspec validate ui-hint-builder --strict`。

## Workflow follow-up

- worktree → review → fix → sync/archive → squash push。
