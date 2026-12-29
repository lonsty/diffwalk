# Proposal

## Why

ref picker 的分支过滤 `visibleBranches()` 在每次调用（渲染、页脚计数、光标移动、点击命中、同步视口等十余处）都对全部分支重新做一遍模糊匹配和排序；过滤输入每敲一个字符会触发多次调用，分支多时重复计算明显。成熟工具（fzf/编辑器 picker）在过滤条件未变时复用上一次的匹配结果。

## What Changes

- `pickerState` 缓存最近一次分支过滤的查询与其排序结果；`visibleBranches()` 在 `filter` 未变且 `branches` 未变（加载/重载后递增版本）时直接返回缓存，不再重新匹配排序。
- 过滤条件变化、分支列表重载（`openPicker` 重建、`pickerReload`）或过滤清空时使缓存失效并重建，结果与原有模糊匹配/排序完全一致（含非 ASCII 分支名）。

## Capabilities

### New Capabilities

（无）

### Modified Capabilities

（无；本 change 通过 `terminal-ui` 的 ADDED 需求补充 picker 过滤结果缓存约束）

## Impact

- 代码：`internal/ui/picker.go`（`pickerState` 缓存字段、`visibleBranches` 缓存逻辑、失效点）。
- 测试：新增回归测试：过滤结果与无缓存逐次计算结果一致、修改过滤立即反映新结果、重载 picker 后缓存失效。
- 不影响其他模块与 CLI。
