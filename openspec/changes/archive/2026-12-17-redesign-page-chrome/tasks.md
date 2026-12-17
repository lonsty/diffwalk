# Tasks

## 1. Header 与 chips

- [x] 1.1 修改 `internal/ui/layout.go`：`pageTitle` 去掉 `diffwalk` 品牌前缀，首段加粗主体色、后续段次级色；新增模式徽标格式化（`[2-dot]`/`[3-dot]`）；`refChip` 名称改用 `theme.Body`，`headerChips()` 在源/目标 chip 前渲染 `s`/`t` 键帽；`refChipZones()` 返回的区间覆盖键帽+chip；`refChipStyled` 悬停包背景覆盖键帽+chip。运行 `go test ./internal/ui -run 'TestChipZones|TestRefChip|TestHeaderNarrow|TestQuickBar'` 并更新受影响断言
- [x] 1.2 修改 `internal/ui/pagespec.go` 的 `treePageSpec.Title`：`!showAll && lowAttention>0` 显示 `N hidden`，`showAll && lowAttention>0` 显示 `N low-attention`；模式使用徽标；diff/refs/repos/claude/help 标题改用无品牌 `pageTitle` 与模式徽标（diff）；新增测试断言 tree 标题含 hidden 计数且无 `diffwalk` 前缀、diff 标题含 `[2-dot]`

## 2. Footer 键帽与状态栏

- [x] 2.1 新增键帽提示格式化辅助（如 `keyHint(keys, desc)`）并改写各页 `Hint`：tree/diff/picker/repo/claude/help 主提示使用键帽样式且精简到主按键（保留 diff 的 `m comment`/`y export`/`Y send`）；`scaffold()` 直接使用已格式化的 hint，不再统一套暗色；tree `Hint` 在 `m.headerEditing()` 时返回 `type n  ⏎ apply  Esc cancel` 上下文提示。更新 `pagespec_test.go`/`status_test.go`/`comment_export_test.go`/`ui_test.go` 相关断言并通过 `go test ./internal/ui`
- [x] 2.2 `statusBarText()` 的临时 notice 颜色从 `theme.Accent` 改为 `theme.Body`；新增/更新测试断言 notice 使用 Body 色且 3 秒过期/优先级不变；运行 `go test ./internal/ui -run 'TestStatusBar|TestNotice'` 通过

## 3. ref picker 位置与过滤计数

- [x] 3.1 `pickerPageSpec.Tail` 返回当前聚焦列的 `cursor/total`（空列表 `0/0`）；`viewPicker` 分支列头在过滤时显示 `matched/total`；更新 `pagespec_test.go` 的 picker `Tail` 断言并新增测试验证位置读数随列/光标变化、过滤计数正确；`go test ./internal/ui -run 'TestPicker'` 通过

## 4. 正文去重与树行标记

- [x] 4.1 去掉 `viewRepoPicker` 的扫描根首行并把 `repoPrefixLines()` 改为 0；更新受影响鼠标行测试（`hover_test.go`、`viewport_test.go`、`repo_picker_test.go`、`model_test.go`）并新增断言正文首行为仓库/分组行、空目录仍显示说明；`go test ./internal/ui -run 'TestRepoPicker|TestViewport|TestMouse'` 通过
- [x] 4.2 去掉 `viewClaudePicker` 的 `running Claude sessions` 正文首行并把 `claudeViewport()` 前缀改为 0；`claudePageSpec.Right` 改为显示当前仓库目录概要、`Chips` 改为 `false`；新增测试断言 claude 页正文首行为会话行或空状态说明、header 无 chips 且有仓库目录；运行 `go test ./internal/ui -run 'TestClaude|TestStatusBar|TestCommentExport'` 通过
- [x] 4.3 在 `tree.go` `renderRow` 为文件行增加固定宽度的已阅 `✓` 标记列（未阅为空格），颜色 `Reviewed`；新增测试断言已阅文件行含 `✓`、未阅不含、选中/未选中行宽一致；运行 `go test ./internal/ui -run 'TestTree|TestHover'` 通过

## 5. 集成验证

- [x] 5.1 运行 `gofmt -l .`、`go vet ./...`、`go vet -tags preview ./...`、`go test -race ./...`，并确认 `openspec validate redesign-page-chrome --strict` 通过
- [x] 5.2 用 `dev_preview` 复核 tree/diff/picker/repo/claude/help 各页 header、footer、标题与正文视觉效果，确认无溢出、无高度跳动、无 `diffwalk` 前缀；同步更新 README 中涉及的截图/键位说明（如有变更）

## Workflow follow-up

- 代码评审通过后，按项目 squash 流程合并到 master。
- 执行 `openspec archive redesign-page-chrome --yes` 同步 specs 并归档。
