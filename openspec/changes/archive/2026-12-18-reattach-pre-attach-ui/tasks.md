# Tasks

## 1. 模式状态与处置动作

- [x] 1.1 `internal/ui/comment.go`：新增 `deleteCommentByID(path, id) bool`（删除指定评论并清理 `comments`/`foldedComments`/`outdatedComments` 后持久化）；新增 `resolveCommentByID(path, id)`（置 `Resolved=true`、清理 folded/outdated 状态、持久化）；新增 `currentOutdatedIndex(id) (idx, total int)` 基于 `outdatedTargets` 返回当前序号。验证：新增单测覆盖按 ID 删除/解决持久化后 reload 仍生效、序号正确。
- [x] 1.2 `internal/ui/comment.go`：新增 `finishOutdatedAction(id, notice string)`：清理 `pendingConfirm`/hover，重新取 `outdatedTargets(m.diffPath)`，非空时把 `reattachID` 切到 `targets[0]` 并保留模式、空时清空 `reattachID` 退出模式，重建显示并保持光标可见，设置结果提示。验证：新增单测覆盖两条 outdated 处理第一条后自动切到第二条、最后一条处理后退出模式。
- [x] 1.3 `internal/ui/comment.go` / `internal/ui/model.go`：扩展 `updateReattachKey` 与 `handleKey` 的 pendingConfirm 分支：`Enter` 走现有校验与 `reattachCurrent` 后调用 `finishOutdatedAction`；`s`/`tab` 下一条循环、`S`/`shift+tab` 上一条循环（不改评论状态）；`x` resolve 当前评论并推进；`d` 首次进入 `confirmDeleteComment` 确认、第二次确认删除当前 `reattachID` 并推进、其他键取消并保持模式；`Esc` 退出并清 pendingConfirm；`i/z/y/Y` 继续被消费不触发页面操作。验证：扩展 `TestReattachModeFlow`/`TestReattachConflictAndNonCommentableLine` 并新增 skip/resolve/delete/二次确认取消的单测。

## 2. 底部信息卡与布局

- [x] 2.1 `internal/ui/comment.go` / `internal/ui/diff.go`：新增原行标签格式化（`was new N`/`was old N`）与 `reattachInfoCardLines(width int) []string`（顶边框标题含 ID、序号 `i/n`、原行标签；原代码引用行 `orig: <Quote>` 展开 tab 折行；正文 `wrapCommentLines(c.Text, inner)` 折行；底边框；高度上限 `max(3, bodyH-3)`，小终端保证代码区至少 3 行或最少 1 行）。验证：新增单测断言信息卡包含 ID、`1/2`、`was new 2`、原代码引用与正文，窄/矮终端高度受限。
- [x] 2.2 `internal/ui/diff.go`：`viewDiff()` 在模式下预留信息卡行、按 `m.diffVisibleRows()` 减少后的代码视口渲染并追加信息卡行，总行数等于 `bodyHeight()`；`diffVisibleRows()` 在模式下返回 `max(1, m.bodyHeight()-reattachInfoCardHeight())`；`openDiff`/`closeDiff`/退出模式后恢复。验证：单测断言模式中正文最后几行为信息卡、滚动时信息卡位置固定、退出模式后恢复全屏代码。

## 3. 状态栏、页脚提示与帮助

- [x] 3.1 `internal/ui/layout.go` / `internal/ui/pagespec.go`：`reattachSummary()` 包含序号 `c1 (1/2) "summary"`；`statusBarText()` 在模式中显示 `outdated <summary> › Enter attach · s skip · x resolve · d delete · Esc cancel`（pendingConfirm 优先）；diff 页 `Hint()` 在模式中列出 `⏎ attach`、`s skip`、`x resolve`、`d delete`、`esc cancel`（确认态显示 `d confirm`、`other cancel`）。验证：单测断言模式状态栏文本、页脚键位提示与确认态提示。
- [x] 3.2 `internal/ui/help.go` / `README.md`：更新 `m` 描述为 outdated 评论处理模式，补充模式键位与底部信息卡说明，更新结果提示示例。验证：`go test ./internal/ui -run TestHelp` 通过，README 与实际行为一致。

## 4. 测试与集成验证

- [x] 4.1 `internal/ui/outdated_test.go`：更新既有重新挂载测试以匹配新状态栏文案与序号；新增底部信息卡内容/固定位置/矮终端布局、skip 循环（正向/反向）、resolve、delete（含二次确认与取消）、自动推进下一条与最后一条退出、模式内快捷键隔离（含 `s`/`x`/`d` 仅作用于 outdated）的测试。验证：`go test ./internal/ui -run 'TestReattach|TestOutdated|TestFooter'` 全部通过。
- [x] 4.2 运行 `gofmt -l .`（无输出）、`go vet ./...`、`go vet -tags preview ./...`、`go test -race ./...` 全部通过；用 `go build -tags preview` 在样例仓库验证 `m` 模式底部信息卡、skip/resolve/delete/re-attach 与自动下一条。验证：全部命令通过且预览行为符合 specs。
