# Design

`computeHeaderFor` 当前：

- `rw := vw(right)`, `sep := fg(Faint, " │ ")`, `sepW := vw(sep)`；
- 循环 `shown < len(segs) && avail > 0`，用 `vw(segs[shown].text)` 判断能否放下；
- `shown > 0` 时 `hl.quick = renderQuickSegs(...)`、`hl.rightBlock = hl.quick + sep + right`，否则 `hl.rightBlock = right`；
- `hl.start = m.width - 1 - vw(hl.rightBlock)`。

新实现：

- 循环中同时累计 `qw += add`（含 `quickGap`），`shown > 0` 后 `rightBlockW = qw + sepW + rw`，否则 `rightBlockW = rw`；`hl.start = m.width - 1 - rightBlockW`。`qw` 与 `vw(hl.quick)` 相等（`quickGap` 是普通空格列宽，每段文本由 key + 空格 + label 组成，均可由 `vw` 快速路径测量；若 `segs[shown].text` 含非简单 rune，`vw` 仍按 `segs[shown].text` 与 `quickGap` 空格独立累计——需确认 `vw` 对每段 `text` 的和等于拼接后的 `vw`：`quickGap` 空格总是简单字符，`vg` 宽度可加）。
- 潜在边界：若某段 `text` 含组合字符（如 label 尾部带组合 mark），逐段 `vw` 之和可能与整串 `vw` 不同（组合字符跨段边界的 grapheme 合并）。为保持 `hl.start` 与旧值逐字节一致，`rightBlockW` 在 `shown>0` 时仍应对 `hl.quick` 计算一次 `vw`（避免重新扫描 `quick + sep + right` 整体，只量 `hl.quick` 单块），或者直接把 `qw` 作为 `vw(hl.quick)`。实现采用对 `hl.quick` 单次 `vw`：保留旧 `start` 语义，同时省去对 `sep + right` 的重复扫描。

`renderQuickSegs`：用 `strings.Builder`，按 `Grow` 估算写入 `keyStyle`、空格、`styledLabel`/`labelStyle` 或用 `WriteString` 保持每段字节顺序不变（原 `keyStyle + " " + labelStyle` 的拼接顺序相同）。
