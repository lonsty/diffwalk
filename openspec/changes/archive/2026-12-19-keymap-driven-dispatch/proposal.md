# Proposal

## Why

`keymap.go` 目前只承载键位文案（帮助、页脚、`--help`、README），而各页面的实际按键分发仍是 `tree.go`、`diff.go`、`picker.go`、`repo_picker.go`、`claude_sessions.go` 中各自手写的 `switch k` 梯子。文案表与处理逻辑分离，已多次出现漂移（如 diff 页 header 渲染 `s`/`t` 却未绑定、tree 页脚 `s t` 无说明、outdated 跳过键不在表内）。最佳实践是让同一张表同时作为分发来源：改键位只改表一处，文案与行为不可能分叉。

## What Changes

- `keyEntry` 增加 `Ctx`（所属页面分发上下文）与 `Bindings`（规范键串到处理函数的绑定）。
- 新增 `keyContext`（tree/diff/picker/repo/claude）与 `keyDispatch` 预构建索引；`m.dispatchContext(ctx, k)` 按规范键串查找并调用绑定的处理函数。
- 删除五个页面的 `switch k` 梯子；`updateTree`/`updateDiff`/`updatePicker`/`updateRepoPicker`/`updateClaudePicker` 改为薄封装调用 `dispatchContext`，各动作提取为 `model` 方法并在键位表中绑定。
- 新增结构性测试：同一上下文内键串不重复、表中每个 binding 可被分发解析、每个上下文均有绑定、页面不再有残留 switch。
- 不同页面间的共享键（`s`/`t`、`c`、`y`/`Y`、`r`、`?`/返回键）仍在各自上下文条目上绑定；模态层（编辑器、outdated 模式、确认态、帮助、文本输入）保持既有独立处理。
- 不改变任何已有键位、文案或用户可见行为；README/帮助无需变化。

## Capabilities

### New Capabilities

### Modified Capabilities

- `terminal-ui`: 新增「键位表驱动页面分发」要求，键位表同时是键位文案与页面按键分发的唯一来源。

## Impact

- 代码：`internal/ui/keymap.go`、`internal/ui/tree.go`、`internal/ui/diff.go`、`internal/ui/picker.go`、`internal/ui/repo_picker.go`、`internal/ui/claude_sessions.go`、`internal/ui/model.go`、`internal/ui/pagespec.go`。
- 测试：新增 `internal/ui/keymap_dispatch_test.go`；既有测试应保持全通过（行为不变）。
