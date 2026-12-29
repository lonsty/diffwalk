# Proposal

## Why

内联评论/回复编辑器每处理一次按键都会调用 `rebuildEditorDisplay`，而该函数先重建一次 diff 显示列表、再滚动定位、再重建第二次。`syncEditorScroll` 只读取编辑器布局，不依赖 diff 显示列表；两次完整重建使每次按键（含字符输入与光标移动）在长文件上多出一倍工作量。

## What Changes

- `rebuildEditorDisplay` 改为先 `syncEditorScroll`，再只调用一次 `rebuildDiffDisplay`，最后 `ensureDiffCursorVisible`。
- 不改变编辑器布局、可见行数、光标位置与滚动偏移。
- 为测试可观测性在 `diffState` 增加显示列表重建计数（仅测试断言用）。

## Capabilities

### New Capabilities

（无）

### Modified Capabilities

（无；本 change 通过 `terminal-ui` 的 ADDED 需求补充性能约束）

## Impact

- 代码：`internal/ui/comment_editor.go`（`rebuildEditorDisplay`）、`internal/ui/diff.go` 与 `internal/ui/model.go`（重建计数）。
- 测试：新增回归测试断言编辑器一次按键最多重建一次显示列表，且编辑器高度与可见行一致。
- 不影响 `internal/git`、`internal/store`、`internal/comment` 与 CLI。
