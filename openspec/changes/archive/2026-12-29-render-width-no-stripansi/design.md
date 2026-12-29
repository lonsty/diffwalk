# Design

## Context

`vw(s)`（style.go）单遍扫描：跳过 ESC/CSI 转义，对 ASCII/盒绘制/箭头/CJK/PUA 等直接累加列宽，遇到其他 rune 回退 ansi.StringWidth(s)。对带 ANSI 的字符串，`vw(s)` 与 `vw(stripANSI(s))` 等价（CSI 被跳过的语义与 stripANSI 的 CSI 状态机一致；stripANSI 移除 ESC 后 vw 看到纯文本，回退分支对同一可见 rune 序列判定一致）。

调用点：`comment_card.go:117`（commentBoxTop `used := vw(stripANSI(label))`）、`comment_card.go:142`（dashedBoxTop 同样）、`layout.go:295`（`vw(truncated) <= avail && vw(stripANSI(truncated)) >= 4`）。后者 `vw(truncated)` 与 `vw(stripANSI(truncated))` 等价，可简化为一次 `vw(truncated)`。

## Goals / Non-Goals

**Goals:**

- 去掉渲染路径上重复的 stripANSI+vw 组合，减少每帧分配。
- 宽度与渲染结果不变。

**Non-Goals:**

- 不改 vw 实现、不改布局规则。

## Decisions

- 直接替换为 `vw(label)` / `vw(truncated)` 并简化 layout.go 的条件。
- 测试验证带 ANSI 的 label/truncated 宽度与 stripANSI 结果一致，以及渲染输出（卡片顶边/页眉）与之前一致。

## Risks / Trade-offs

- [非 CSI 转义序列差异] → stripANSI 与 vw 对 ESC 后非 `[` 的处理：stripANSI 状态 1 遇非 `[` 回到 text（丢弃 ESC 但保留后续字符），vw 状态 stEsc 遇下一 rune 直接进入 stCSI 并等待终止字节，可能把字符当 CSI 参数直到 0x40..0x7e。若字符串含非 CSI ESC 序列（如 OSC `ESC ] ...`），两者可能不同。仓库自动生成的样式只含 SGR CSI（`\033[...m`），且 stripANSI 也是按 CSI 结束符 0x40-0x7e；对 SGR 二者一致。为稳妥，仅在 vt 测试覆盖含 SGR 的字符串；若担心非 CSI 可保留 stripANSI 场景？——实际项目 render 生成的只有 SGR，且 vw 的 stEsc 处理对 `ESC[` 正常。接受该等价性。
