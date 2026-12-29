# Proposal

## Why

diff 页搜索高亮在每一帧、每一条可见行上都重新做一次 `strings.ToLower(m.searchQuery)`、`strings.ToLower(plain)` 以及朴素的前缀扫描来定位匹配区间（`highlightLine`）。`refreshSearch` 已经在查询变化时扫过一遍全部行，匹配结果可以一次算好；逐帧重复小写化与扫描在长行/大文件下放大渲染成本（fzf/编辑器类工具都在查询变化时预计算匹配区间）。

## What Changes

- 在 `searchState` 缓存查询小写形式与每行匹配区间（spans），由 `refreshSearch` 一次计算（同时用于 finding hits 与高亮），查询清空或 diff 重载时清空。
- `highlightLine` 直接消费预计算的 spans 与当前匹配颜色，不再逐帧 ToLower/匹配；渲染行为（包括当前命中颜色、monochrome 主题、多字节与 ANSI 定位）保持不变。

## Capabilities

### New Capabilities

（无）

### Modified Capabilities

（无；本 change 通过 `diff-viewer` 的 ADDED 需求补充搜索高亮渲染约束）

## Impact

- 代码：`internal/ui/diff.go`（`refreshSearch`、`highlightLine`、`applyDiffLoaded`/`diffReload` 清理）、`internal/ui/model.go`（`searchState` 字段）。
- 测试：新增/补充搜索高亮回归测试（查询、切查询、清空、重载、含 ANSI/多字节行、当前匹配颜色）。
- 不影响其他模块与 CLI。
