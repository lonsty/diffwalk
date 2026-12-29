# Design

## Context

`widthOf` = `widthOfASCII`（纯 ASCII 字节状态机，遇高字节/0x7f 返回 false）+ rune 回退循环（`for _, r := range s`）。含 `✓`、PUA 图标、CJK 的串每次都要扫两遍，第一遍还做了失败的前缀检查。

## Goals / Non-Goals

**Goals:** 单遍扫描、ASCII 字节路径无 rune 解码、非 ASCII 才解码；与旧实现逐字节等价（含 0x7f、控制字节、CSI、非法 UTF-8 行为）。

**Non-Goals:** 不改 `vw`/`simpleWidthRune`/`isWide`/`isZeroWidth` 语义，不改调用方。

## Decisions

- 单循环 `for i := 0; i < len(s);`：
  - state=stText：`b := s[i]`；若 `b < 0x80`：`i++`，按原 ASCII 语义（0x1b→stEsc；<0x20 计 0；其余含 0x7f 计 1）。若 `b >= 0x80`：`r, size := utf8.DecodeRuneInString(s[i:])`，`i += size`，按 PUA/isZeroWidth/isWide/default 计列（非法 UTF-8 时 DecodeRuneInString 返回 RuneError size=1，与原 `range` 行为相同）。
  - state=stEsc：消费一个字节（原实现消费一个 rune 进入 stCSI；多字节 rune 其余字节在 stCSI 中逐字节跳过，因都 >=0x80 不可能是终止符，结果一致），`state = stCSI`。
  - state=stCSI：`i++`，若 `b >= 0x40 && b <= 0x7e` 则 `state = stText`。高字节字节值都 > 0x7e，不会误终止，与原 rune 比较一致。
- 保留纯 ASCII 连续块的 8 字节快路径（`plainASCII8`）在 stText 分支前，保持已测得的 ASCII 加速。
- `widthOfASCII` 被单遍 `widthOf` 吸收并移除；旧的 `widthOfASCII` 单测改为直接对照 `refWidthOf`。
- 与旧 rune 循环等价性对照测试：包括 0x7f、控制字节、CSI、非法 UTF-8、多字节 rune 在 ESC 后、PUA、combining、emoji。

## Risks / Trade-offs

- [等价性细节] ESC 后跟多字节 rune 时两实现的消费粒度不同但状态与列数结果相同（验证测试覆盖）。
- [性能] ASCII 块路径不变，非 ASCII 串省掉一次前缀扫描。
