# Design

## Context

`widthOf(s)` 状态机：stText 累加可见列；`\033` 进入 stEsc/stCSI 直到 `0x40..0x7e` 终止符返回 stText；可见 rune：ASCII 可打印 +1；PUA `0xE000..0xF8FF` +1；`isZeroWidth` +0；`isWide` +2；其它 +1。

纯 ASCII 字符串（全部字节 `< 0x80`）中：
- `0x1b` 起始 CSI（后续参数字节 `0x20..0x3f`，终止 `0x40..0x7e`），与状态机相同处理。
- `0x20..0x7e` 可见字符 +1。
- 其他控制字节（`<0x20` 不是 ESC 或 `0x7f`）在 r<0x20 或 <0x7f 分支均不计数；ASCII 路径里也要按旧语义：`0x7f` 落入 `case r < 0x7f` 不成立？旧代码：`case r < 0x20: `空；`case r < 0x7f: n++` → 0x7f 走后续 `isZeroWidth`(false)/`isWide`(false) → default `n++`。注意旧实现对 r=0x7f 实际是 +1（与 vw 的 fast path 一致？vw 里 0x7f 不在 `r >= 0x20 && r < 0x7f`，simpleWidthRune(0x7f)=false → fallback ansi）。为保持 widthOf 行为一致，ASCII 快速路径遇 `0x7f` 也回落 rune 循环（或按旧逻辑 +1；回落更稳妥）。
- 非 ESC 控制字节 `< 0x20` 在旧代码里 +0，ASCII 路径同样 +0 处理；`0x7f` 旧代码走 default 分支 +1，ASCII 路径遇 `0x7f` 回落原 rune 循环。

## Goals / Non-Goals

**Goals:** 纯 ASCII/含 SGR 的串不进入 rune 解码；结果逐输入一致。

**Non-Goals:** 不改 `vw` 的 grapheme fallback，不改 `widthOf` 的 rune 语义。

## Decisions

- `widthOf` 开头调用 `asciiWidth(s) (int, bool)`：遍历字节；对 `0x1b` 进入 CSI 跳过到终止字节；`0x20..0x7e` 计数；其余返回 ok=false。ok=true 直接返回计数，否则执行原 rune 循环（遇 `>=0x80` 的串会做一次额外 ASCII 前缀扫描，代价有限；也可以只对快速判定循环在遇到非 ASCII 时立即返回 false）。
- 测试：对比旧 rune 实现的随机/边界输入（SGR、box chars、CJK、PUA、combining、emoji、控制字节），断言 `widthOf` 与参考实现一致。

## Risks / Trade-offs

- [等价性] CSI 终止与 ESC 非 `[` 序列：旧状态机把 ESC 后任意字符都视作进入 stCSI（`case stEsc: state=stCSI; continue` 不看下一字符），所以 ESC 后跟一个字符进入 CSI，直到 0x40..0x7e。ASCII 路径必须复制同一状态机（用字节状态机即可）。
- [性能] 非 ASCII 串多一次前缀扫描；热点多数为 ASCII。
