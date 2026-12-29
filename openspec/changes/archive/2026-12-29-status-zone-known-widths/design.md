# Design

- `makeStatusToken(text)` = `widthOfSimple` 一次扫描；新增 `makeStatusTokenKnown(text, w, simple)` 直接返回 `statusToken{text, w, simple}`。
- 固定 token：
  - `fg(m.theme.Reviewed, "✓")`：文本 `✓` 宽 1（`✓` 在 `simpleWidthRune` 的 dingbats 范围 0x2700..0x27BF），simple；字节形式 `open + "✓" + "\033[39m"`（open 为空时为 `"✓"`），与 `fg` 相同。
  - `fg(m.theme.LowAttention, "low")`：宽 3，simple。
  - `faint(plain)`：`plain` 是 ASCII `+N -M` 等（`statOfPlain` 输出），宽 `len(plain)`，simple；字节 `"\033[2m" + plain + "\033[22m"`。
  - 非 dimmed `statOf(f, m.theme)`：宽度已知为 `+N -M` 的可见宽度（`statOfPlain` 返回的宽度或计算），但文本含样式；`statOf` 返回 `(text, plainW)`，`plain` 即 `vw(text)` 宽度且为 ASCII/样式，simple。用 `makeStatusTokenKnown(stat, width, true)`。注意 `statOf` 返回的 width 即 plain 宽度（旧测试验证）且 stat 只含 ASCII/数字/样式 → simple。
- `fileCommentCounts(path)` 快速路径：`m.comments[path]` 为空且 `m.outdatedComments[path]` 为空时返回 `commentCounts{}`；只做一次查找（`byFile := m.comments[path]; outdated := m.outdatedComments[path]; if len(byFile) == 0 && len(outdated) == 0 { return commentCounts{} }`）。语义与 `comment.Count(nil, nil)` 相同（零值）。
- `renderRow` 中 `vw(sep)`（分隔符 `" · "` 固定宽 3，simple）改 `sepW := 3` 并加注释？先前 review 提醒硬编码风险；为兼顾，保留一次 `vw(sep)` 或常量组合：`const statusZoneSep = " · "` + `sepW = 3` 用测试保障。选择：`sepW := 3` 并注释常量来源，测试 `TestStatusZoneSeparatorWidth` 断言 `vw(fg(theme.Faint, " · ")) == 3`。

验证：参考对照测试 + 新增 `status_zone_known_widths_test.go`。
