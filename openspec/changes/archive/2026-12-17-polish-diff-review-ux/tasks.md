# Tasks

## 1. diff 页滚轮不改变光标（internal/ui）

- [x] 1.1 修改 `internal/ui/diff.go` 的 `scrollDiff`：仅调整 `diffOff` 并夹到合法范围，删除 `pullCursorIntoViewport` 调用与函数（或改名为不修改 `diffCur`）；验证：更新 `internal/ui/comment_store_test.go` 的 `TestDiffCursorHalfPageBoundsAndWheel`，断言滚轮后 `diffOff` 变化而 `diffCur` 保持原行，且键盘 `j`/`space` 仍保持光标可见；`go test ./internal/ui -run TestDiffCursorHalfPageBoundsAndWheel` 通过

## 2. 折行代码行的评论卡片去重（internal/ui）

- [x] 2.1 在 `internal/ui/comment_meta.go` 的 `diffLineMeta` 增加折行组尾标记（如 `groupEnd bool`），并在 `parseSideBySideMeta` 中标注每个折行组最后一个显示行；验证：扩展 `internal/ui/comment_meta_test.go` 的 `TestParseDiffMetaSideBySide`（或新增测试）断言组首/续行/组尾的 `continuation` 与 `groupEnd`
- [x] 2.2 修改 `internal/ui/diff.go` 的 `rebuildDiffDisplay`（及 `ensureDiffCursorVisible` 所用索引）：折行续行共享组首逻辑 `codeIdx`，仅在 `groupEnd` 显示行后追加一次评论卡片，折叠高亮覆盖整组；验证：新增模型测试用并排带续行的渲染行在长行保存评论，断言组尾下方仅有 1 张卡片，折叠后整组显示行带 `CommentLine`，光标在续行时 `x`/`d`/`m` 作用于同一评论；`go test ./internal/ui` 通过

## 3. ref picker 双击分支默认确认（internal/ui）

- [x] 3.1 在 `internal/ui/mouse.go` 的 `pagePicker` 分支列点击处理中检测双击并确认分支默认项：双击当前分支（目标端）选 working tree，否则选分支 tip（`git.Ref{Branch}`），调用 `finishPick` 并丢弃首次单击产生的提交加载命令；验证：新增模型测试覆盖单击分支仅加载提交、双击非当前分支选该分支 tip 并关闭 picker、双击目标端当前分支选 working tree、双击后未执行提交加载；`go test ./internal/ui` 通过
- [x] 3.2 更新 `internal/ui/help.go`、`README.md` 的 ref picker 鼠标说明，并验证帮助/文档与行为一致（相关模型/帮助测试通过）

## 4. 统一底部状态栏与临时提示自动消失（internal/ui、cmd、docs）

- [x] 4.1 在 `internal/ui/layout.go` 实现统一状态栏决策（错误 > 加载 > 临时提示 > 页面默认 hint），`scaffold` 页脚按该决策渲染；加载/错误反馈不再作为主体前缀行出现；验证：新增/更新模型测试断言 `reloading…`、`rendering…`、`scanning repositories…`、`sending…`、`git failed`、`ignore config`、`scan failed`、`openErr` 显示在页脚且主体首行/行数不变（`treePrefixLines()`/`repoPrefixLines()` 回到 1）；`go test ./internal/ui` 通过
- [x] 4.2 从 `viewTree`、`viewRepoPicker`、`viewClaudePicker`、`viewDiff` 移除主体前缀反馈行与 `rendering…` tail 拼接，空树说明块高度按剩余行数修正；更新受影响测试（如 `ignore_ui_test.go`、`repo_picker_test.go`、`model_test.go` 的可见性断言保持通过）；验证：`go test ./internal/ui` 通过
- [x] 4.3 为临时提示增加自动过期：定义 `statusTTL = 3 * time.Second` 与 `noticeExpiredMsg{gen}`、通知发送器绑定（`main.go` 在创建 program 后注入 `p.Send`，测试不绑定避免阻塞），在 `Update` 包装层检测 `notice` 变化更新代号并调度过期消息；验证：新增测试断言过期消息按代号清除当前提示、旧代号不清除新提示、新提示重新计时，以及快捷键清空提示仍生效；`go test ./internal/ui` 通过
- [x] 4.4 更新 `internal/ui/help.go`、`README.md`、`cmd/diffwalk/main.go` 的 usage/说明中关于底部状态栏反馈、自动消失与 diff 滚轮/ref picker 双击分支的描述；验证：帮助测试与文档一致

## 6. 折行逻辑行光标与全页面滚轮只滚动视口（internal/ui、docs）

- [x] 6.1 在 `internal/ui/comment_meta.go` 增加 `logicalLine`/`logicalLineByDelta`，`moveDiffCursor`、`G`、hunk/搜索定位、点击与加载后均把 `diffCur` 规范化到折行组首行并按逻辑行跳过续行；验证：`TestWrappedGroupIsOneLogicalCursorStep` 断言整组高亮、`j`/`k` 跳过续行、点击续行落在组首
- [x] 6.2 所有列表页滚轮只滚动视口：`viewport.clamp/scroll`，树/仓库/Claude/帮助/diff/ref 选择器滚轮改偏移量、不改光标与焦点，ref 分支列滚轮不加载提交；`Update` 包装层对滚轮消息只夹取偏移不跟随光标；验证：`TestMouseWheelDoesNotKeepCursorOutOfView`、`TestWheelScrollsEveryPageWithoutMovingCursor`、`TestPickerWheelFollowsPointerColumnWithoutChangingFocus` 通过，`TestMouseWheelAndDoubleClick` 断言树光标不变
- [x] 6.3 更新 `help.go`、`README.md`、`cmd/diffwalk/main.go` usage 与 OpenSpec delta specs/design 中关于滚轮与折行逻辑行光标的描述

## 5. 集成验证

- [x] 5.1 运行 `gofmt -l .`、`go vet ./...`、`go vet -tags preview ./...`、`go test -race ./...` 并确认全部通过；用 `dev_preview` 或 pty 脚本验证滚轮不改变 diff 光标、折行评论只出现一次、双击分支确认、状态栏反馈与 3 秒消失行为

## Workflow follow-up

- 按项目流程在实现并验证后同步 specs、归档变更并合并到 master。
