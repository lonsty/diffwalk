# Design

## Context

`widthOfASCII` 逐字节：`>=0x80` 返回 false；state=text 时 `0x1b` 进 esc，`<0x20` 计 0，`<0x7f` 计 1，`0x7f` 返回 false；esc/csi 状态跳过 CSI 序列。

## Goals / Non-Goals

**Goals:** 在 text 状态下，连续 8 个 `0x20..0x7e` 字节整块计 8，跳过 8 字节；其余交给原逐字节循环。

**Non-Goals:** 不改 rune 回退路径、不改 vw、不改 SGR 语义。

## Decisions

- 循环结构：`for i < len(s)`；若 `state == stText && i+8 <= len(s)`，取 8 字节，检查每个字节是否在 `0x20..0x7e`（用递减/掩码检查：`b-0x20 < 0x5f`，即 `b >= 0x20 && b <= 0x7e`），全部满足则 `n += 8; i += 8; continue`；否则按原逐字节步骤处理 `s[i]` 并 `i++`。需保证 `0x1b`（0x1b<0x20）不满足、`0x7f` 不满足。
- 逐字节分支保留原状态机；与旧实现完全等价。

## Risks / Trade-offs

- [等价性] 块检查条件不接受 ESC/控制/高位，安全；所有边界由原逐字节循环兜底。测试覆盖含 ESC、控制字节、高位字节、混合串与纯 ASCII 长串。
