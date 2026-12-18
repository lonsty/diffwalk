# Tasks

## 1. 预挂载状态

- [x] 1.1 `internal/ui/model.go` / `internal/ui/comment.go`：model 增加 `hasPreAttach bool`、`preAttachOld, preAttachNew int`；实现 `setPreAttach(mt)`（可评论且无冲突才设置，否则设置拒绝提示并保持原状态）、`clearPreAttach()`、`preAttachTarget()`；在 `openDiff`/`closeDiff`/`resetTransient`/`reload`/`r` 刷新与 `finishOutdatedAction` 中清除预挂载。验证：新增单测覆盖设置/拒绝/清除与切换文件不残留。
- [x] 1.2 `internal/ui/comment.go`：`updateReattachKey` 中光标移动后若 `hasPreAttach` 让预挂载跟随（新行可评论且无冲突则更新锚点，否则清除）；`Esc` 在预挂载态只清除预挂载并保持模式，普通态退出；`Enter` 在预挂载态挂载预挂载目标、普通态挂载光标行；`s`/`S`/`Tab`/`x`/`d` 在预挂载态按普通语义处置当前评论并清除预挂载。验证：单测覆盖跟随、`Esc` 两级取消、`Enter` 确认与处置键行为。

## 2. 预挂载预览卡

- [x] 2.1 `internal/ui/comment.go` / `internal/ui/diff.go`：抽出可复用的卡片内容生成（ID/序号/原行标签/原代码引用/正文，支持虚线边框变体）；`preAttachCardLines(width int) []string` 生成 `╭┄ ... ┄╮`/`┆`/`╰┄┄╯` 虚线预览卡标题含 `pre-attach cN · was new M`；`diffDisplay` 增加 `isPreAttach bool`，`rebuildDiffDisplay()` 在预挂载锚点行组 `groupEnd` 后展开预览卡行；`viewDiff()` 在 `hasPreAttach` 时隐藏底部信息卡并恢复完整代码视口高度、渲染 `renderPreAttachRow`。验证：单测断言预览卡出现在目标行下方、内容完整、边框为虚线、底部信息卡消失、滚动时预览卡随行移动、终端宽度不溢出。

## 3. 模式鼠标

- [x] 3.1 `internal/ui/model.go` / `internal/ui/comment.go`：`tea.MouseMsg` 分支在模式内改为调用 `handleReattachMouse(msg)` 并跳过 quick/ref/transient 处理；实现滚轮 `scrollDiff(±3)`（不改光标/预挂载）、Motion 仅更新 hover、左键单击可评论行移动光标并进入预挂载、不可评论/冲突行提示拒绝、双击同 `codeIdx` 直接执行挂载并推进下一条（不保留预挂载阶段）；使用 `clickCode` 作为双击键避免滚动索引漂移。验证：以 `tea.MouseMsg` 构造滚轮/单击/双击事件测试，并断言点击 ref chip/quick 区域不触发普通动作。

## 4. 状态栏、页脚与帮助

- [x] 4.1 `internal/ui/layout.go` / `internal/ui/pagespec.go`：模式普通状态提示补充单击预挂载与双击一步挂载；预挂载状态状态栏显示 `pre-attach <summary> › Enter attach · Esc cancel`，页脚切换为 `⏎ attach`、`esc cancel`。验证：单测断言两种状态文案。
- [x] 4.2 `internal/ui/help.go` / `README.md`：补充模式内鼠标操作说明（滚轮滚动、单击预挂载虚线预览、双击一步挂载、Esc 先取消预挂载）并更新帮助测试。验证：`go test ./internal/ui -run TestHelp` 通过，README 与实际一致。

## 5. 测试与集成验证

- [x] 5.1 `internal/ui/outdated_test.go`（或新增 `reattach_mouse_test.go`）：覆盖预览卡渲染与定位、滚轮不改状态、单击预挂载与跟随、单击拒绝（不可评论/冲突）、Esc 取消预挂载回信息卡、双击一步挂载与自动下一条、模式内鼠标不触发普通操作；确认既有测试全部通过。验证：`go test ./internal/ui -run 'TestReattach|TestOutdated|TestPreAttach'` 通过。
- [x] 5.2 运行 `gofmt -l .`（无输出）、`go vet ./...`、`go vet -tags preview ./...`、`go test -race ./...` 全部通过；用 `go build -tags preview` 在样例仓库验证模式内滚轮、单击预挂载虚线卡、双击一步挂载与自动下一条。验证：全部命令通过且预览行为符合 specs。
