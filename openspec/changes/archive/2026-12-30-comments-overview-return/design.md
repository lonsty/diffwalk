# Design: comments-overview-return

## Decisions

1. `internal/ui/diff.go`（diffState 或 model 顶层）：新增 `diffFromOverview bool` 字段（放在 diffState 中，随 diff 生命周期）。
2. `commentsOpenSelected`：设置 `m.commentsPage = ...` 后、`openDiff(node)` 之前置 `m.diffFromOverview = true`（但注意 `openDiff` 不重置它；`closeDiff` 消费并清除）。
3. `closeDiff()`：先 `fromOverview := m.diffFromOverview; m.diffFromOverview = false`；同步树光标等逻辑只在去树页时做（`syncTreeCursorToDiff` 仅当 `!fromOverview`）；`m.cur` 置为 `pageComments`（fromOverview 时）否则 `pageTree`；其余清理不变。注意 fromOverview 时不要 `m.commentsPage.jumpSet = false`? 保留 `jumpSet=false` 即可。
4. 其它打开 diff 的路径（`tree.go`、`pagespec.go` 鼠标、`gotoAdjacentFile`、`diffFileNav`）：只要进入时把 `m.diffFromOverview = false`（`openDiff` 里若未被 commentsOpenSelected 标记就清零——更简单：`openDiff` 不清，`commentsOpenSelected` 在调用 openDiff 前设置，其他路径在 `openDiff` 开头清零再由调用方设置？采用：`openDiff` 不改该标志；在 `tree.go`/鼠标/`gotoAdjacentFile` 调用前设置 `m.diffFromOverview = false`。为避免遗漏，在 `openDiff` 开头清零，并在 `commentsOpenSelected` 中改为调用 `openDiff` 后再设置 `m.diffFromOverview = true`）。
5. 返回时选中项：`closeDiff` 的 overview 分支按保存的 `jumpID/jumpPath` 在**当前** `commentsVisible()` 中重新定位光标（找不到则退回 0），再 `syncCommentsViewport()`；不再依赖跳转时缓存的索引（diff 期间外部写入/过滤变化会让列表重排）。`closeDiff` 两侧都调用 `syncTreeCursorToDiff()`，之后从总览返回树页时光标也停在该文件。`diffCompare` 在去总览时不清 `cursor/offset`；`finishPick` 清 `diffFromOverview` 并回到树页；从总览跳转的 diff 打开 Claude 选择器时 `prevPage` 记为 `pageComments`，关闭时清标志并返回总览。
6. `pagespec.go` commentsPage 的 `Badge`/`Title` 不变；帮助页 `diff-esc` Long 追加 "or back to the comments overview when opened from it"；README `## Comments overview` 与 `## Keys` diff 表更新（UPDATE_README=1）。
7. 测试 `internal/ui/comments_page_test.go`：跳转返回总览保留排序/过滤/光标；普通树页打开 diff Esc 回树；跳转后 `J` 到下一文件再 Esc 仍回总览；总览 Esc 层级不变。
