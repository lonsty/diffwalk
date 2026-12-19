# Tasks

## 1. 移除 lipgloss 与 min/max 清理

- [x] 1.1 `internal/ui/style.go`：`terminalIsDark` 改用 `termenv.HasDarkBackground()`；`go.mod` 移除 `lipgloss` 直接依赖并把 `github.com/muesli/termenv` 提升为直接依赖（`go mod tidy`）；`go test ./internal/ui -run TestThemeForValueAutoDetectsBackground` 通过。
- [x] 1.2 删除 `internal/ui/render.go` 的 `min`/`max` 与 `internal/git/git.go` 的 `min`，改用 Go 内置函数；`go build ./...` 与 `go test ./internal/git ./internal/ui -run 'TestWidth|TestFit'` 通过。

## 2. NO_COLOR 单色模式

- [x] 2.1 `internal/ui/style.go`：`Options.NoColor`、`monoTheme`，`OptionsFromEnv` 中 `NO_COLOR` 非空时强制单色主题并优先于 `DIFFWALK_THEME`；新增主题测试覆盖 `NO_COLOR=1`、`NO_COLOR=1`+`DIFFWALK_THEME=dark`、未设置时行为不变。
- [x] 2.2 `internal/ui/diff.go`：`renderWithDelta` 增加 `noColor` 参数，NoColor 时对 delta 输出 `stripANSI`（保留行号文本可解析），更新 `loadCmdModeOpt` 与 `rerenderCmd` 调用点；测试断言 NoColor 下 `renderWithDelta` 输出不含 ANSI 且 `parseDiffMeta` 仍可解析行号。

## 3. 树页过滤与未审阅跳转

- [x] 3.1 `internal/ui/model.go` + `tree.go` + `pagespec.go` + `keymap.go`：`changeListState` 新增 `filterMode`/`filter`；`rebuild()` 应用路径过滤；树页 `/` 进入过滤输入态（可打印字符/Backspace/Enter/Esc 处理），`Badge` 显示 `filter <query>`，`Hint` 显示过滤态键帽；无匹配时正文显示说明；新增 `tree-filter` 键位表条目。
- [x] 3.2 树页 `u` 跳到下一个未审阅文件（循环、滚动可见、全部已审阅提示）；新增 `tree-next-unreviewed` 键位表条目；`UPDATE_README=1 go test ./internal/ui -run TestReadmeKeymapUpToDate` 更新 README 键位块。
- [x] 3.3 新增 `internal/ui/tree_filter_test.go`：覆盖过滤输入/匹配/无匹配/Enter 保留/Esc 清除、`u` 跳转循环与全已审阅提示、过滤态快捷键不触发。

## 4. 验证

- [x] 4.1 `gofmt -l .`、`go vet ./...`、`go vet -tags preview ./...`、`go test ./...` 全部通过；`go mod tidy` 后无多余依赖。
