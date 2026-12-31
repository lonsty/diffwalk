# Design

- `internal/ui/diff.go` 新增 `diffCopyLine(k string) (tea.Model, tea.Cmd)`：
  - 取当前光标行 `m.diffCur` 的 `diffLineMeta`（越界/无元数据/非 commentable 即 hunk 头、装饰行或空 diff）→ `setNotice("nothing to copy on this line")`，不写剪贴板。
  - 行文本：优先 `m.diffLineText[anchorKey(mt.old, mt.new)]`（原始 diff 行，不含行号/装饰/颜色）；缺失时回退到 `mt.quote`（`parseDiffMeta` 已在统一与侧边布局下截出代码文本、去掉行号与右侧填充）。
  - 复制：`out := m.clipOut; if out == nil { out = os.Stdout }; io.WriteString(out, clipboardSequence(text))`（复用 OSC 52/tmux 透传，与 `exportComments` 同路）。
  - 提示：`copied <path>:<line> (<n> chars)`，n 为 UTF-8 字节数；行号取 new 优先、否则 old；非 commentable 为 `nothing to copy on this line`。
- 键位：`internal/ui/keymap.go` 的 `diff-compare`（`c`）保持不动（diff 页 `c` 仍切 compare 模式并返回上一页）；新增 `diff-copy-line` 条目使用未占用的 `C`（`Keys: "C"`, `ReadmeKeys: "`C`"`, `HintKey: "C"`, `Short: "copy"`, `Long: "copy the current code line to the clipboard"`, `Usage: true`, `Ctx: ctxDiff`, `Bindings: bindKey(model.diffCopyLine, "C")`），diff 页 idle hint 行保持不变（实测 100 列宽下加入 `C copy` 会挤掉 `Y send`/`? help`；`C` 在帮助页与 README 键位表可见）；README 键位表经 `UPDATE_README=1 env -u NO_COLOR go test ./internal/ui -run TestReadmeKeymapUpToDate` 重新生成，并在 README diff 页说明里加一条复制说明。
- `diff-copy-line` 在注释编辑器打开时不触发（编辑器独占按键，已有 `diffEditorOpen` 拦截）。
- 测试：新增 `internal/ui/diff_copy_line_test.go`，覆盖原始行文本复制（`diffRaw` 提供 `diffLineText`）、合成行 `quote` 回退、hunk 头/空 diff 提示且不写剪贴板、侧边布局 quote、剪贴板输出等于 `clipboardSequence`、提示文案；`keymap_dispatch_test.go` 的 ctxDiff 键表加 `C`。
