# Design

## Context

`widthOf` 是单遍字节驱动扫描（8 字节 ASCII 块 + 字节分支 + 高字节 `utf8.DecodeRuneInString`）。`trackWidth` 只在 `l.needsVW == false` 时遍历 `for _, r := range s`，若 `unsafeWidthRune(r)` 为真（`r==0x1b` 与 `0x20..0x7e` 除外，且不在 `simpleWidthRune` 白名单）则置 `needsVW`。

## Goals / Non-Goals

**Goals:** 单次扫描同时产出宽度与 `simple` 标志；`lineBuilder` 去掉 `trackWidth` 独立扫描；输出/宽度/displayWidth 与旧完全一致。

**Non-Goals:** 不改 `vw`/`simpleWidthRune`/`isWide`/`isZeroWidth` 定义，不改 `widthOf` 公开行为（保留 `widthOf(s) int` 包装）。

## Decisions

- 在 `widthOf` 的扫描循环中维护 `simple := true`（`widthOfSimple(s) (int, bool)`）：
  - ASCII 8 字节块（`plainASCII8`：0x20..0x7e）全部 simple，直接跳过。
  - 文本状态 ASCII 字节：`0x1b` 不标记（ESC 属于快速路径）；非 ESC 控制字节 `< 0x20` 与 `0x7f` 标记 `simple=false`（不计或计 1 按旧宽度语义）；`0x20..0x7e` 计 1 且保持 simple。
  - 高字节解码出的 rune：`simple = false` 当且仅当 `!simpleWidthRune(r)`。
  - 转义状态（stEsc/stCSI）：宽度仍按字节推进；旧 `trackWidth` 不区分转义状态，对整个字符串做 rune 判定，所以转义状态下遇到高字节也要解码并做 `simpleWidthRune` 判定，ESC 后紧跟的多字节 rune 消费后同样进入 stCSI（被跳过的字节都 >= 0x80，不可能是 0x40..0x7e 终止符），控制字节/0x7f 同样标记 `simple=false`。
- `widthOf(s)` 实现为 `n, _ := widthOfSimple(s)`；`lineBuilder.add`/`addColored` 调用 `widthOfSimple` 一次拿到宽度与标志，删除 `trackWidth` 与 `unsafeWidthRune`。

## Risks / Trade-offs

- [等价性细节] `unsafeWidthRune` 对 ESC 与 0x20..0x7e 之外的所有 rune 返回 `!simpleWidthRune(r)`；实现必须逐类核对（控制字节、0x7f、高字节、转义内 rune）。测试用随机/边界输入对照旧的 `widthOf` + `unsafeWidthRune` 逐 rune 循环结果。
