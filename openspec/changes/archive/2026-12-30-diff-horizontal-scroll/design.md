# Design

## 状态

```go
// diffState
diffHOff int  // horizontal scroll offset in visible columns (0 = none)
diffWide bool // at least one rendered plain line is wider than diffWidth()
```

- `applyDiffLoaded`（渲染结果落地处）计算 `diffWide = anyLineWiderThan(plain, diffWidth())` 并把 `diffHOff = 0`；`diffRaw` 重渲染同样走 `applyDiffLoaded`。
- `openDiff`、`diffReload`、`diffFullKey`、`diffLayoutKey`、`diffWhitespaceKey`、`closeDiff` 归零 `diffHOff`（其中 layout/whitespace 会重新加载 -> applyDiffLoaded 已归零）。
- 光标在长行组间移动不改变 `diffHOff`。

## 渲染

- 在 `viewDiff` 主循环中，代码行（非 selected/hovered 时先 `clip(line, w)`）改为：
  ```go
  if m.diffHOff > 0 && !d.isComment && !d.isEditor && !d.isPreAttach {
      line = scrollLineColumns(line, m.diffHOff)  // ANSI-aware left trim of visible columns
      // then fit/clip to w (or w - 0)
  }
  ```
  注意选中/悬停高亮的 `withHover(line, selected, hovered, theme)` 需要作用在原始 full-width 行上，然后对结果按列偏移。实现顺序：`line = withHover/applyBg(...)` → 若 `diffHOff > 0` 且 `d.isComment/Editor/PreAttach` 则保持原样不滚动；否则 `line = ansi.TruncateLeft(line, hoff, "")`（`charmbracelet/x/ansi` 已导入 layout.go，diff.go 可 import）并 `clip(line, w)`。
- `selected/hovered` 的 `fitWidthW` 快速路径与偏移不能同时用：当 `diffHOff > 0` 时总是走 `clip(line, w)`。
- 高亮行（搜索高亮）是在 clip 前 `highlightLine`，`ansi.TruncateLeft` 会保留 SGR 序列并正确处理多字节宽度；`clip` 已处理 ANSI。
- `diffHOff` 夹紧：`maxOff = max(0, maxPlainWidth - diffWidth())`；渲染与按键都使用 `clamp(m.diffHOff, 0, maxOff)`。为避免每帧扫描所有行，`applyDiffLoaded` 预计算 `diffMaxW int`（plain 行最大可见宽度，用 `widthOfSimple(row)` 或 vw(stripANSI(row))）。
- `diffWide = diffMaxW > diffWidth()`。

## 按键

- `func (m model) diffScrollLeft(k string) (tea.Model, tea.Cmd)`: `m.diffHOff = clamp(m.diffHOff - 8, 0, maxOff)`，返回。
- `func (m model) diffScrollRight(k string) (tea.Model, tea.Cmd)`: 若 `maxOff == 0`：`m.setNotice("no long lines to scroll")`（仅当 `m.diffHOff == 0`，避免每按提示？保留每次按都提示是常见 no-op 反馈；与 diffFold「no comments in this file」一致）；否则 `m.diffHOff = clamp(m.diffHOff + 8, 0, maxOff)`。
- 键位：
  - `{ID: "diff-scroll-left", HelpSec: secDiff, ReadmeSec: rmDiff, Keys: "shift+←", ReadmeKeys: "`Shift+←`", Long: "scroll long diff lines left", Usage: true, Ctx: ctxDiff, Bindings: []keyBinding{bindKey(model.diffScrollLeft, "shift+left")}}`
  - `{ID: "diff-scroll-right", ... Keys: "shift+→", ReadmeKeys: "`Shift+→`", Long: "scroll long diff lines right", ... "shift+right"}`
- 注意 helpKeyWidth 可能因 `shift+←` 变宽：现有最宽 Keys 是 `shift+↓ shift+↑`（15 列）和 `← → home end`；`shift+←` 9 列，不会超过。
- 页脚 tail：在 `diffPage.Tail` 末尾（行进度前）当 `m.diffHOff > 0` 时写入 `col <hoff>  `；不新增 hint（页脚已满）。

## 测试

- `diff_hscroll_test.go`：
  - 构造 `[]string{"@@ -1,2 +1,2 @@", "  1 ⋮  1 │" + strings.Repeat("abcdefghij", 8)}` 之类长行；`diffMaxW > diffWidth()` → `diffWide true`；
  - 按 Shift+Right（直接 `m.Update(tea.KeyMsg{Type: tea.KeyShiftRight})` 与 CSI `\x1b[1;2C`）后 `diffHOff == 8`，`viewDiff` 中该行不再含开头 8 列且可见后半段；
  - 夹紧到 maxOff；Shift+Left 回到 0；
  - 短行文件 Shift+Right → notice no long lines to scroll，hoff 不变；
  - 注释卡片与编辑器行在 hoff>0 时渲染包含完整文本（不被左截）；
  - `diffReload`/`openDiff`/`applyDiffLoaded` 归零 hoff；tail 含 `col 8`；
  - 更新 keymap dispatch ctxDiff 键列表加 `shift+left`/`shift+right` 并确保 `keyMsg` 构造器支持它们。
