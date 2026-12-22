# Proposal

## Why

回复评论时，用户按 `a` 打开回复编辑器，编辑器会原位替换评论卡片，只剩一个空输入框，看不到之前的根评论和回复。回复往往需要引用上下文，看不到历史就难以写清回应。

## What Changes

- 回复编辑器改为单张复合卡：上方以只读方式展示当前线程的既有消息（根评论正文、根评论作者、每条回复的作者/时间分割线与正文），下方用一条 `reply` 分割线隔开输入区。
- 输入区初始为空，保存后向线程追加消息，不替换根评论；既有回复消息只读，不能在编辑器中修改。
- 历史行超出编辑器可用高度时，优先保留最近的若干历史行，顶部显示 `… N earlier lines` 省略行；输入区始终至少保留一行可见，输入增多时历史区域先收缩并截断。
- 编辑器内联位置、软换行、编辑键、`Esc` 二次确认丢弃、`Ctrl+C` 退出确认、空回复不追加、已解决评论默认折叠等既有行为保持不变；根评论编辑器（`i`）不变。

## Capabilities

### New Capabilities

无。

### Modified Capabilities

- `terminal-ui`: 回复编辑器（`a`）在输入区上方只读展示线程历史，历史溢出时显示省略行，输入区优先保留可见行。

## Impact

- `internal/ui/comment_editor.go`（回复编辑器快照、高度计算、光标行与滚动、复合卡渲染）、`internal/ui/comment_card.go`（历史行渲染复用）。
- 测试：`internal/ui/comment_thread_test.go`、`internal/ui/editor_test.go`。
- 文档：`README.md` 回复编辑器说明。
