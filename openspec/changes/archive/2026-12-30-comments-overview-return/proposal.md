# Proposal: 从评论总览跳转 diff 后返回总览页

## Why

评论总览页按 `Enter` 跳到某条评论的 diff 行后，`Esc`/`q` 目前直接回到树页，用户丢失了筛选/排序上下文，必须重新按 `C`、重新设置过滤与排序才能继续审阅下一条。成熟工具（GitHub PR 的 "files changed" 与单个文件评论面板、VS Code 的 Comments 视图与编辑器）在从列表跳到条目后，返回会回到列表并保持选中项。本轮记录"总览跳转"的来源：从总览页 `Enter`/双击进入 diff 后，`Esc`/`q` 返回评论总览页（保留过滤/状态过滤/排序与选中项），而普通从树页打开 diff 仍返回树页。

## What Changes

- 新增 `diffFromOverview bool` 状态：仅在 `commentsOpenSelected` 跳到 diff 时置位；`closeDiff` 若该标志为真则返回 `pageComments`（而不是 `pageTree`），并清除标志；树页/`J`/`K` 等普通打开路径保持返回树页。
- 返回总览页时保留筛选、状态过滤、排序与当前评论选中（按 path+id 找回）；总览页的 `Enter` 跳转仍按现有语义定位到锚定行。
- 行为边界：在跳转后的 diff 页用 `J`/`K` 切到其他文件、或切换比较模式/ref 时，返回仍回到总览页（保留选中 id，若该评论不再可见则退回光标 0）；`closeCommentsOverview` 仍回树页。
- keymap 无需新增键；帮助页 `diff-esc`/`comments-cancel` 文案与 README（Diff/评论总览小节）说明返回路径；spec delta 写入 `terminal-ui`；新增测试覆盖跳转返回、普通打开仍回树、过滤/排序保留、`J`/`K` 后返回、Esc 层级。

## Assumptions

- 返回总览页只在 diff 这一跳的 `Esc`/`q` 生效；总览页自身的 `Esc` 清过滤顺序不变。
- 标志不持久化，切换页面或返回树页后清除。
