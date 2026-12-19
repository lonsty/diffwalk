# Proposal

## Why

双击检测在 tree/diff（`clickRow`/`lastClick`/`clickCode`）、ref picker（`clickRow`/`clickCol`/`lastClick`）、repo picker 与 Claude 会话页（`clickRow`/`lastClk`）、header quick bar（`quickClickKey`/`quickClickAt`）各处复制了相同的时间窗比较与「单击记录 / 双击清零」逻辑，新增列表页容易再次复制；帮助文案对 tree 行的描述也与实际（双击）不一致。

## What Changes

- 抽取共享的双击检测状态 `clickTracker{key, at}` 与方法 `hit(key, now)`：同一 key 在 `doubleClickMs` 内再次点击返回 true（并清零），否则记录当前点击并返回 false。
- tree/diff/outdated/picker（左列与右列）/repo/Claude/header quick bar 统一改用 `clickTracker`；列表页共用一个 tracker，picker 用带列号的 key，header quick bar 独立一个 tracker，避免行、列、快捷按钮之间互相干扰（与现有分字段隔离等价）。
- tree 帮助文案 `mouse-click` 的「click it again」对齐为 double-click 表述（与实际行为和其他页一致）；不保留旧文案。
- 帮助覆盖层鼠标规则保持不变：只响应滚轮，不因点击关闭。
- 行为保持等价：同一目标在 400ms 内两次左键单击触发双击动作；不同目标、超过时间窗或单击后即时再次按下只算单击。

## Capabilities

### New Capabilities

### Modified Capabilities

- `terminal-ui`: 鼠标交互要求补充「统一双击检测」与帮助覆盖层滚轮规则说明；`mouse-click` 文案不再写 “click it again”。

## Impact

- 代码：`internal/ui/mouse.go`（新增 `clickTracker`）、`internal/ui/model.go`（`inputState`）、`internal/ui/picker.go`（picker 状态）、`internal/ui/repo_picker.go`、`internal/ui/claude_sessions.go`、`internal/ui/pagespec.go`、`internal/ui/comment_outdated.go`、`internal/ui/quickpick.go`、`internal/ui/keymap.go`（文案）。
- 测试：`internal/ui/hover_test.go`、`internal/ui/picker_focus_mouse_test.go`、`internal/ui/reattach_mouse_test.go`、`internal/ui/editor_test.go`、`internal/ui/feature_units_test.go`、`internal/ui/keymap_single_source_test.go`；新增 `internal/ui/click_tracker_test.go`。
