# Tasks

## 1. tree 根行与目录计数中性配色

- [x] 1.1 `internal/ui/tree.go`：`viewTree` 根行改为 `bold(fg(m.theme.Body, m.projectName())) + fg(m.theme.Dim, "/")`；`renderRow` 目录计数改为三态中性递进（未开始 `Dim`、部分已审阅 `bold(fg(Body, ...))`、全部已审阅 `Reviewed`），移除目录行的 `m.theme.Accent` 引用；验证 `go build ./...` 通过。
- [x] 1.2 测试（`internal/ui/chrome_test.go`）：断言根行输出不包含 `m.theme.Accent` 的 ANSI 序列且包含加粗主体色的名称与暗色 `/`；断言三种目录状态的计数颜色分别为 Dim/Body/Reviewed 且都不含 Accent；验证 `go test ./internal/ui -run TestTree` 通过。

## 2. 目录计数与文件状态区右对齐

- [x] 2.1 `internal/ui/tree.go`：抽出共享右边缘计算（`diffBarWidthFor` + `width-1-barW > prefixW+2` 阈值，输出 `zoneLimit/barW/includeBar`），文件行与目录行共用；目录行在 `includeBar` 时把计数右对齐到 `width-1-barW-1` 并保留最右端条形槽宽度，否则右对齐到 `width-1`；验证文件行条列起点仍为 `width-1-barW`，不改变现有文件行裁剪优先级。
- [x] 2.2 测试：在无图标、构造目录行与带条文件行同宽的模型上断言两者右侧文字末列相等（40/60/100 列）；窄到不显示条列时目录计数末列为 `width-1`；`TestDiffBarColumnConsistentAcrossRows` 等现有测试保持通过，验证 `go test ./internal/ui` 通过。

## 3. 评论编辑器让出鼠标与恢复

- [x] 3.1 `internal/ui/diff.go`：`openCommentEditor()` 改为返回 `tea.Cmd`，成功打开返回 `tea.DisableMouse()`，不可评论行返回 nil；`saveEditor()` 返回 `tea.EnableMouseAllMotion()`；同步更新 `updateDiff` 的 `case "i"` 与 `handleDiffMouse` 双击调用点（`pagespec.go`），验证 `go build ./...` 通过。
- [x] 3.2 `internal/ui/comment.go`：`updateCommentEditor` 的确认丢弃分支、`cancelled` 分支与 `saved` 分支分别透传/返回 `tea.EnableMouseAllMotion()`；保留编辑器打开时忽略 `tea.MouseMsg` 的防护；验证 `go vet ./...` 通过。
- [x] 3.3 测试（`internal/ui/keymap_test.go` / `comment_store_test.go`）：用命令类型断言（调用 `cmd()` 得到的消息类型是否为 `disableMouseMsg` 对应命令返回值）验证 `i` 打开编辑器返回禁用鼠标命令、保存/取消/确认丢弃返回启用鼠标命令、不可评论行不返回禁用命令；保留鼠标隔离测试通过，验证 `go test ./internal/ui` 通过。
- [x] 3.4 文档：`internal/ui/help.go` mouse 段补充“评论编辑器打开期间终端原生拖选可用”说明；`README.md` Mouse 与 tree 说明同步根行/目录计数中性色、对齐方式与编辑器让出鼠标；验证 `go test ./internal/ui -run TestHelp` 通过。

## 4. 集成验证

- [x] 4.1 运行 `gofmt -l .`（无输出）、`go vet ./...`、`go vet -tags preview ./...`、`go test -race ./...` 全部通过。
- [x] 4.2 用 `go run -tags preview .` 在样例仓库渲染 tree，确认根行与目录计数无主题强调色、目录计数与文件状态区右边缘共线、窄宽度回退到行尾；验证 `openspec validate tree-tones-editor-mouse --strict` 通过。
