# Tasks

## 1. 统一预挂载路径

- [x] 1.1 `internal/ui/comment.go`：`updateReattachKey` 光标移动改为统一调用 `followCursorPreAttach()`：可评论且无冲突且当前评论未 resolved 时进入/更新预挂载（即使此前未预挂载），否则清除预挂载；`Enter` 统一走 `confirmReattachTarget`（无预挂载时按光标行校验，拒绝不可评论/已占用/已解决并提示）；`startReattach` 进入模式不自动预挂载。验证：新增单测覆盖键盘 `j/k` 自动预挂载、`Enter` 确认、光标落到头/冲突行清除并提示。
- [x] 1.2 `internal/ui/pagespec.go` / `internal/ui/comment.go`：鼠标单击与键盘移动一致进入预挂载，双击等价定位并直接确认；`preAttachAllowed`/`confirmReattachTarget` 检查当前评论 `Resolved`，已解决时拒绝并提示 `resolved outdated comment cannot be attached`。验证：单测覆盖双击/单击/已解决拒绝与既有鼠标测试通过。

## 2. 引用块格式

- [x] 2.1 `internal/ui/comment.go`：新增引用块渲染函数（`\t` 展开 4 空格、每行前缀 `> `、折行保留前缀与宽度不超 `inner`），`reattachInfoCardLines` 与 `preAttachCardLines` 用 `> <quote>` 替换 `orig: `；信息卡/预览卡高度上限不变。验证：单测断言信息卡与预览卡含 `> TWO`、不含 `orig:`，长行/多行折行宽度正确。

## 3. 已解决 outdated 留在循环

- [x] 3.1 `internal/ui/comment.go`：新增 `outdatedAllTargets(path)`（含已解决，ID 升序）；模式循环、`currentOutdatedIndex`、`reattachSummary` 使用该列表；`startReattach` 优先选第一条未解决，否则选第一条已解决；`finishOutdatedAction` 按 `outdatedAllTargets` 中当前 ID 之后推进/回绕；无未解决但有已解决时按 `m` 仍进入模式。验证：新增单测覆盖进入优先级、只有已解决时进入、循环切换与推进、`Esc` 退出。
- [x] 3.2 `internal/ui/comment.go` / `internal/ui/diff.go`：已解决评论的信息卡复用现有已解决样式（标题 `fg(theme.Added, "✓ resolved") + fg(theme.Dim, " · "+loc)`，卡片配色不新增只读特例）；`resolveCommentByID` 改为 toggle（`x` 重新打开已解决评论为未解决并持久化，与 active `x` 语义一致）；`confirmReattachTarget` 拒绝已解决评论挂载。验证：单测断言 `✓ resolved` 标题与 `theme.Added` 色码、`x` toggle 后计数与列表状态变化、已解决不可挂载。
- [x] 3.3 `internal/ui/outdated_test.go` / `reattach_mouse_test.go`：扩展 `outdatedModeModel` 支持 resolved 夹具并更新既有模式测试（循环含已解决、已解决拒绝挂载、状态栏标签）。验证：`go test ./internal/ui -run 'TestOutdatedMode|TestPreAttach|TestReattach'` 全部通过。

## 4. 文档与集成验证

- [x] 4.1 `internal/ui/help.go` / `README.md`：说明统一预挂载路径、引用块显示与已解决 outdated 评论循环/重新打开行为；更新帮助页模式说明。验证：`go test ./internal/ui -run TestHelp` 通过，文档与实际一致。
- [x] 4.2 运行 `gofmt -l .`（无输出）、`go vet ./...`、`go vet -tags preview ./...`、`go test -race ./...` 全部通过；用 `go build -tags preview` 在样例仓库验证键盘/鼠标统一预挂载、引用块卡片、已解决评论循环与重新打开。验证：全部命令通过且预览行为符合 specs。
