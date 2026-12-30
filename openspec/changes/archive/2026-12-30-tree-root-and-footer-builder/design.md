# Design

- **treeRootLine**：旧实现 `" " + bold(fg(Body, name)) + fg(Dim, "/")`、追加 `"  " + repoBranchLabel(status)` 与 `"  " + treeStatusSegments(status)`，`!statusOK` 时 `trimWidth(fill(root,w),w)`，否则 `fill(trimWidth(root,w),w)`。
  - 新实现用 `lineBuilder`（便于复用 `addBoldColored`/`addColored`/`add` 与 `Width`/`needsVW`）或 `strings.Builder` + `widthOfSimple` 跟踪；最终调用与旧实现相同的 `trimWidth`/`fill` 逻辑（在 builder 字符串上），保证字节一致（包括非 simple 宽度时 `trimWidth` 走 `ansi.Truncate`）。若 builder 已输出相同字节，则后续仅一次 `trimWidth`/`fill` 扫描，比多次 `+` 分配更省。
  - 也可把 `fill`/`trimWidth` 合并为：若宽 < w 直接 `sb.WriteString(strings.Repeat(" ", w-wide))`；若宽 > w 走 `ansi.Truncate`。注意旧实现顺序不同：`statusOK` 路径先 `trimWidth` 再 `fill`（trim 后宽 <= w 再补），`!statusOK` 路径先 `fill` 再 `trimWidth`（fill 后宽 >= w，trim 到 w）——结果在 ASCII 情况下都是把内容截到 w 或补到 w，但非 simple 宽度下两者可能不同；新实现保留各路径原有顺序以确保一致。
- **footerLineMode**：逐段计算宽度与裁剪的数学保持不变，只把最终 `badgeSeg + main + spaces + tailSeg` 的拼接改为一次 `strings.Builder` 预分配；`badgeSeg` 的 `clip(badgeSeg, maxW)`、`tailSeg` 的 `ansi.TruncateLeft`、`main` 的 `trimWidth`/`clip` 仍复用原函数，避免在复杂裁剪路径上重写。此改动主要消除尾部 `fill(content, w)` 与 `strings.Repeat` 的中间分配。
- **测试**：`internal/ui/tree_root_footer_builder_test.go`：`refTreeRootLine`（复制旧实现）、`refFooterLineMode`（复制旧实现），组合状态：repo 名长/短、statusOK true/false、staged/modified/untracked/ahead/behind 各值、branch/detached/empty；宽度 1..160；badge 空/长、main 空/长、tail 空/长、hover true/false、主题 dark/light/mono/自定义。

- **修正**：`trimWidth` 在非 simple 宽度（如 U+1F680 emoji、组合字符）时改用 grapheme 感知的 `vw` 判断与 `ansi.Truncate`，修复根行/任何裁剪行在 emoji 下溢出一列的问题（此前 pre-existing）；`footerLineMode` 在任一相邻片段非 simple 时按 `vw(badgeSeg+main)` 计算内容宽度，避免跨片段 grapheme 的填充偏差；`footerBadge` 与徽章片段的 `Grow` 估算计入准确 SGR 字节数；`treeRootLine` 的 builder 通过 `add` 记录分隔空格宽度。参考测试中的徽章实现内联为独立副本。
