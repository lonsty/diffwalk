# Design

## Context

- 树页状态在 `changeListState`（`files`、`showAll`、`rows`、`cursor`、`offset`、`tree`），`rebuild()` 按 `showAll` 过滤 `files` 后 `diff.BuildTree` + `Annotate` + `refreshRows`。
- 键位文案在 `keymap.go` 单一表中，页脚 hint/帮助页/`--help`/README 全由表派生；README 由 `TestReadmeKeymapUpToDate` 校验，`UPDATE_README=1` 重写。
- 主题由 `style.go` 的 `themes` map 与 `themeForValue`/`OptionsFromEnv` 决定；diff 渲染经 `renderWithDelta` 起 delta 子进程。
- `terminalIsDark` 变量只调一次 `lipgloss.HasDarkBackground()`，lipgloss 是唯一直接依赖；lipgloss 本身内部用 `termenv`（`Output.HasDarkBackground`），termenv 已是间接依赖。
- `internal/ui/render.go`、`internal/git/git.go` 各有一个与 Go 内置 `min` 重叠的 `func min(a, b int) int`（ui 还多了 `func max`）。

## Goals / Non-Goals

**Goals:**
- 树页 `/` 过滤态：`filterMode bool`、`filter string` 放入 `changeListState`（作为树/变更列表 feature 状态）；输入态键处理在 `updateTree`/`handleKey` 前拦截（与 diff 搜索同类）；过滤影响 `rebuild()` 的可见文件集与空状态。
- `u` 跳到下一个未审阅文件：纯函数 `nextUnreviewedRow(m, from)` 便于测试；循环；无结果时 `setNotice`。
- `NO_COLOR`：`Options.NoColor bool`，`OptionsFromEnv` 读取；`themeForValue` 在 NoColor 时返回单色 Theme（所有颜色字段 ""，Name "mono"）；`renderWithDelta` 在 NoColor 时对 delta 输出 `stripANSI`（保留 `1 ⋮ 1 │` 行号结构，`parseDiffMeta` 依据去掉 ANSI 后的文本可正常解析）；diff 调用方继续传 `themeName`（mono→`--dark` 占位，输出随后剥离 ANSI）。注意 `NO_COLOR` 与 `DIFFWALK_THEME` 优先级：`OptionsFromEnv` 先判 `NO_COLOR`，再判 `DIFFWALK_THEME`。
- 移除 `lipgloss`：`terminalIsDark = func() bool { return termenv.HasDarkBackground() }`；go.mod 删 `github.com/charmbracelet/lipgloss`，将 `github.com/muesli/termenv` 从 indirect 提升为 require。
- 删除 `internal/ui/render.go` 的 `min`/`max` 和 `internal/git/git.go` 的 `min`，用 Go 内置。

**Non-Goals:**
- 不改 `diff.BuildTree`/`Annotate` 接口；过滤在 UI 层 `rebuild()` 构造可见列表时完成。
- 不改 diff 搜索。
- 不改低关注规则。

## Decisions

### 过滤在 rebuild 层做
`rebuild()` 遍历 `m.files` 时同时应用 `showAll` 与 `filter`（`strings.Contains(strings.ToLower(f.Path), strings.ToLower(m.filter))`）。目录通过 `BuildTree` 从过滤后的文件派生，因此空目录自动消失；`diff.Annotate` 重新计算目录计数，与过滤列表一致。标题统计 `counts()` 仍来自 `m.files`（全量），过滤态徽章显示 `filter <query>`、`tail` 的 `rows` 反映过滤后行数。过滤为空时不改变任何行为。

备选：在 `diff.FileEntry` 上加 `Matched` 并在渲染层过滤——需要改 `VisibleRows`/`renderRow` 多处；rebuild 层最省且与 `showAll` 一致。

### 过滤输入态的处理位置
在 `treePage` 的 `Keys` 闭包中（与其他树键一起）判断 `m.filterMode` 时优先消费可打印字符/Backspace/Enter/Esc；`treePage.Badge` 返回 `filter <query>`（过滤输入态或过滤非空时）；`Hint` 在 `filterMode` 时返回 `type to filter  ⌫ delete  ⏎ keep  esc clear`（复用 `search-*` 键帽 ID）。过滤态下其它树快捷键不触发（不进入 `updateTree`）。`Esc` 清除过滤并退出输入态；`Enter` 退出输入态保留过滤；`/` 在已有过滤时重新进入输入态并保留文本。

从 diff 页返回树或 reload 后 `filter` 保留（`rebuild()` 始终应用）。切换 ref/compare 后 `reload` 会 `rebuild()`，过滤继续生效；用户可用 `Esc` 清除。为防意外，`openPicker`/`openDiff` 不清理 `filter`（只清 `filterMode`）。

### `u` 未审阅跳转
`updateTree` case `"u"`：在 `m.rows` 中从 `cursor+1` 循环找第一个 `!IsDir && File != nil && !File.Reviewed`；找到则设置 `cursor`、`ensure...`（树用 `syncViewport`）；找不到则 `setNotice("all files reviewed")`。cur 是目录行时同样从下一行开始。

### NO_COLOR 实现
单色主题 `monoTheme := Theme{Name: "mono"}`（所有颜色字段为空串）。`fg("", s)` 返回 `s`（`sgrFgOpen("")==""`），`bgc` 同理；`bold`/`faint` 仍输出 ASCII 权重转义——`NO_COLOR` 规范允许字重？规范只说颜色；但测试"不包含颜色 SGR"——bold `\033[1m` 不是颜色。但可能影响 `stripANSI` 后布局一致。为使"完全不输出 ANSI"更彻底，可在 mono 下让 `bold`/`faint`/`underline`/`italic` 也返回纯文本——需要调用 `m.bold()` 之类的实例方法？这些是包级函数被大量调用。折中：按 `NO_COLOR` 规范只禁颜色，保留加粗/淡显不强制去掉。但 spec 我写的是"不输出颜色转义"；测试断言输出不含 `38;`/`48;` 颜色 SGR。同时 delta 输出经 `stripANSI` 全剥（delta 既输颜色又输 bold）→ diff 内容完全无 ANSI。

具体：`Options.NoColor` 在 `OptionsFromEnv` 中 `strings.TrimSpace(os.Getenv("NO_COLOR")) != ""`。`themeForValue` 增加 mono 分支：当 opts.NoColor 时 theme=monoTheme，忽略 `DIFFWALK_THEME`。`renderWithDelta(raw, width, themeName)` 需要知道 NoColor：调用方 `m.opts.NoColor` 传入 → 新增参数 `noColor bool`。`deltaArgs` 保持传 `--dark`（mono 无 `light` 名）。`applyDiffLoaded` 的 `plainTexts`/`parseDiffMeta` 基于 `stripANSI`，剥离后仍可解析行号。

### 移除 lipgloss
`go.mod` 需要更新：把 `github.com/muesli/termenv v0.16.0` 改成 direct require，删除 lipgloss 行；然后 `go mod tidy` 会清除仅 lipgloss 用的间接依赖（`x/cellbuf` 等，但 bubbletea 可能也用它，tidy 会判断）。

## Risks / Trade-offs

- **过滤态与快捷键冲突**：树页 `i`、`a`、`c` 等单个可打印字符在过滤态被当查询字符——与 diff 搜索态一致（搜索态下可打印字符属于查询）。测试需覆盖。
- **README 键位块**：新增 `tree-filter`、`tree-next-unreviewed` 条目后 `TestReadmeKeymapUpToDate` 会失败，需 `UPDATE_README=1` 重生成。
- **NO_COLOR 与测试**：既有测试用 `DefaultOptions()`（NoColor=false）不受影响；`OptionsFromEnv` 测试需 `t.Setenv("NO_COLOR","")` 或考虑既有环境。
- **移除 min/max**：`internal/git` 内 `min` 可能被同包测试用到；`go test ./internal/git` 验证。`render.go` 的 `min`/`max` 被大量调用——Go 1.27 内置同名函数可直接替换，无需参数类型改动（都是 int）。
- **lipgloss 移除后 `terminalIsDark`**：termenv 与 lipgloss 底层同一 `output.HasDarkBackground`，行为一致；`termenv.HasDarkBackground` 对非终端回退深色，与 lipgloss 相同。

## Migration Plan

1. `style.go`：`Options.NoColor`、`monoTheme`、`themeForValue`/`OptionsFromEnv` 优先级、`terminalIsDark` 换 termenv；`go mod tidy`。
2. `diff.go`：`renderWithDelta(..., noColor bool)` 及调用点（`loadCmdModeOpt`、`rerenderCmd`）。
3. `tree.go`/`model.go`/`keymap.go`：过滤态字段与键处理、`rebuild()` 过滤、`emptyTreeLines` 过滤无匹配文案、`treePage.Badge/Hint`、`u` 跳转。
4. 测试：`tree_filter_test.go`、theme NO_COLOR 用例；`UPDATE_README=1 go test ./internal/ui -run TestReadmeKeymapUpToDate`；全量测试 + `go mod tidy`。
