# Design

- 旧：`clip(s,w)`：`w<=0` 返回 ""；`vw(s)<=w` 返回 s；否则 `ansi.Truncate(s, w, "…")`（注意 Truncate 按列宽截断内容并追加省略号占位，输出显示宽度 vw(t) <= w）。
  `fill(t,w)`：`w2 := vw(t); if w2 < w 返回 t + Repeat(" ", w-w2)`。
- 新 `fillClip(s, width)`：
  ```
  if width <= 0 { return "" }
  w, simple := widthOfSimple(s)
  if !simple { w = vw(s) }   // widthOfSimple 的简单集与 vw 一致（既有假设）
  if w > width {
      t := ansi.Truncate(s, width, "…")
      tw, tSimple := widthOfSimple(t)
      if !tSimple { tw = vw(t) }
      if tw < width { return t + strings.Repeat(" ", width-tw) }
      return t
  }
  if w < width { return s + strings.Repeat(" ", width-w) }
  return s
  ```
  - 需确认 `widthOfSimple` 返回 simple==true 时 w 等于 vw(s)（现有 `zoneWidthSimple`/`trimWidth` 已依赖）。
- `pickerLeftHeader` 内部已 `clip(lc,width)`，调用点 `fill(lc,leftW)` 改 `fillClip(lc,leftW)` 仍一致（结果不超宽只会补空格；或直接传未裁剪 lc 给 fillClip，去掉内部 clip？保留内部 clip 以免行为变动，仅把外层 `fill(clip(lc,leftW),leftW)` 换成 `fillClip(lc,leftW)` 并删除内部重复 clip）。
- `padColumn` `out[i] = fillClip(ln, width)`。
- `viewPicker` 行：`line = fillClip(line, leftW)`；右列同理；列头 `fillClip(lc,leftW)+sep+fillClip(rc,rightW)`（pickLeftHeader 返回未裁剪 raw? 为最小改动：pickerLeftHeader 保留返回 clipped 结果，改调用 `fillClip(lc, leftW)` 仍正确（因为已 ≤ width，只会补齐））。
- 参考测试：`refFillClip(s,w)` 用旧 `fill(clip(s,w),w)`；`TestFillClipMatchesReference` 多输入多宽度（0..80）。`TestViewPickerMatchesReference`：由于改动只在行组装，对现有 picker 测试已覆盖输出；可加一个对照：构造 model 后手算旧 `fill(clip(...))` 对比 `fillClip`（已在 fillClip 测试）。benchmark `BenchmarkFillClip`/`BenchmarkRefFillClip`。

## 右侧列头保留 fill 语义

`pickerRightHeader` 不裁剪自身内容（与 `pickerLeftHeader` 不同）；旧代码为 `fill(rc, rightW)`，超宽时原样返回由 `scaffoldLines` 的 `trimWidth` 在终端边缘截断，不追加省略号。因此 `viewPicker` 列头行只将 `fill(lc, leftW)` 换为 `fillClip(lc, leftW)`，右侧保留 `fill(rc, rightW)`；回归测试 `TestViewPickerRightHeaderKeepsOverflow` 保证超宽右侧列头不被 `fillClip` 加省略号。
