# Proposal

## Why

`diffState` 相关字段（路径、原始/渲染行、元数据、显示列表、光标/滚动、整文件开关、加载代际、搜索状态）仍平铺在 `model` 上；diff 页的模态优先级（编辑器 > outdated 模式 > 搜索 > 帮助/确认）在 `model.go`、`pagespec.go`、`layout.go` 与 `mouse.go` 各判断一遍。新增加 diff 页交互时需要同时改 4–5 处判断，且字段归属不清。本 change 收敛 diff 页状态与模态判断。

## What Changes

- `model` 内嵌 `diffState`（`diffPath`、`diffOldPath`、`diffFile`、`diffRaw`、`diffLines`、`diffPlain`、`diffMeta`、`diffLineText`、`diffHunks`、`diffOff`、`diffCur`、`diffDisplay`、`diffCodePos`、`diffFull`、`diffLoading`、`diffOpened`、`diffGen`、`clickCode`）与 `searchState`（`searchMode`、`searchQuery`、`searchHits`、`searchIdx`）；字段提升保持现有选择器与测试不变。
- 新增 diff 页模态判断助手（如 `diffModal()` / `inDiffOutdated()` / `diffSearchActive()`），统一 `model.go`、`pagespec.go`、`layout.go`、`mouse.go` 中的重复条件判断（如 `m.cur == pageDiff && m.reattachID != "" && !m.showHelp`），行为不变。
- 新增反射约束测试断言 diff/search 字段归属内嵌状态单元。

## Capabilities

### New Capabilities

（无）

### Modified Capabilities

- `terminal-ui`: 补充 diff 页状态与模态优先级由单一归属与统一判断约束，不改变任何用户可见行为。

## Impact

- `internal/ui/model.go`：新增 `diffState`/`searchState` 并嵌入；替换重复模态条件。
- `internal/ui/pagespec.go`、`layout.go`、`mouse.go`、`diff.go`：改用统一的模态判断助手。
- 不改 CLI、键位、界面文案、持久化格式与用户可见行为。
