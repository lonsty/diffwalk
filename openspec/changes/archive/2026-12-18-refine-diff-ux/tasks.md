# Tasks

## 1. delta 渲染隔离与主题透传

- [x] 1.1 `internal/ui/diff.go`：`deltaArgs(width, themeName)` 追加 `--no-gitconfig` 与 `--light`/`--dark`；`renderWithDelta(rawDiff, width, themeName)` 由 `loadCmd`/`rerenderCmd` 传入当前主题。
- [x] 1.2 测试：`deltaArgs` 含 `--no-gitconfig` 与主题标志；现有解析/编辑器测试保持通过。

## 2. 评论快捷键 `i` 与编辑器未保存退出二次确认

- [x] 2.1 `internal/ui/diff.go`：diff 页 `case "m"` 改为 `case "i"` 打开/编辑评论（`m` 不再触发）；`commentEditor` 增加原文记录与 `dirty()`；`updateCommentEditor` 在 `Esc` 时未修改直接关闭、有修改首次进入确认态（再次 `Esc` 丢弃，其他键取消确认并继续编辑、不写入该键）；`statusBarText` 优先显示确认提示。
- [x] 2.2 文档与提示：`internal/ui/pagespec.go` diff hint、`internal/ui/help.go`、`cmd/diffwalk/main.go` usage、`README.md` 的 `m` 改为 `i`，补充退出确认说明。
- [x] 2.3 测试：`i` 打开编辑器、`m` 不再打开；空/未修改 `Esc` 直接关闭；修改后首次 `Esc` 显示确认提示且不关闭、再次 `Esc` 丢弃不保存、其他键取消并继续编辑（该键不入文本）；更新原使用 `m` 与单次 `Esc` 取消的测试。

## 3. diff 内评论导航

- [x] 3.1 `internal/ui/diff.go`：新增 `}` / `{` 跳下一个/上一个评论（按渲染行顺序，含已折叠与已解决，落到折叠评论自动展开，边界回绕，无评论提示且不移动光标）；`pagespec.go`/`help.go`/`main.go`/`README.md` 同步键位。
- [x] 3.2 测试：多评论前后跳转与回绕、折叠自动展开（含已解决默认折叠）、无评论提示不移动。

## 4. 主题自适应 `auto`

- [x] 4.1 `internal/ui/style.go`：`DIFFWALK_THEME` 默认 `auto`，经 `lipgloss.HasDarkBackground()`（可注入测试）选 dark/light，失败/无法检测回退 dark；`dark`/`light` 显式生效，未知值回退 dark；`theme.Name` 同时传给 `deltaArgs`。
- [x] 4.2 测试：`auto` 浅色/深色判定、显式 `light`/`dark` 不查询终端、未知值回退 dark；`--help`/`README.md` 更新 `DIFFWALK_THEME` 取值说明。

## 5. 验证与收尾

- [x] 5.1 `gofmt -l .`、`go vet ./...`、`go vet -tags preview ./...`、`go test -race ./...` 全部通过；`openspec validate refine-diff-ux --strict` 通过。
