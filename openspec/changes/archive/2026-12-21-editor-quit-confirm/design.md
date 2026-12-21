# Design

## Context

`updateCommentEditor` 与 `handleKey` 的 `modalEditor` 分支目前对 `KeyCtrlC` 直接返回 `tea.Quit`；编辑器已有 `confirmDiscard` 处理 Esc 丢弃确认。编辑器有 `dirty()` 判断是否修改过文本。

## Decisions

- `commentEditor` 增加 `confirmQuit`；新增 `editorCtrlC()`：已确认则 `tea.Quit`，未确认且 `dirty()` 则置 `confirmQuit`（清 `confirmDiscard`）并停留，否则 `tea.Quit`。
- `updateCommentEditor` 在 `confirmDiscard` 检查前处理 `confirmQuit`：下一个键清除 `confirmQuit`；若仍为 Ctrl+C 由 `editorCtrlC` 再确认，否则直接消费并保持编辑。
- 状态栏在 `statusBarText` 中于 `confirmDiscard` 前显示退出确认文案。

## Risks / Trade-offs

- 习惯用 Ctrl+C 直接退出的用户在脏编辑器里需要按两次；这是期望的防误退保护。
