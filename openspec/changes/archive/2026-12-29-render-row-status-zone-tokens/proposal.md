# Proposal: 行状态区宽度复用简单扫描与右对齐宽度

## Why

`renderRow` 每次对状态区拼接串调用通用 `vw`（含 grapheme 回退判定），并在 `rightAlign` 内部再次 `widthOf` 重扫同一串；而状态区文本几乎全为简单宽度字符（ASCII、样式转义、PUA/符号、CJK）。复用 `widthOfSimple` 的单遍扫描结果（`simple` 为真直接取宽度，否则回退 `vw`），并让 `rightAlign` 接受已知宽度，可省去整区重复扫描。同时 `simpleWidthRune` 未包含 supplementary PUA（如 Nerd Font 图标 U+F0189），导致含评论图标的行落入 `ansi.StringWidth` 回退且被重复扫描。

## What Changes

- `style.go`：`simpleWidthRune` 增加补充私用区（0xF0000..0xFFFFD）覆盖 Nerd Font 图标；新增 `zoneWidthSimple(s)`（`widthOfSimple` 简单路径 / `vw` 回退）与 `lineBuilder.rightAlignWidth(suffix, sw, limit)`（复用已知宽度）。
- `tree.go`：`renderRow` 中整区宽度、截断后的区宽改用 `zoneWidthSimple`/`widthOf`，右对齐改用 `rightAlignWidth`；裁剪后的宽度与 builder 维护的 `widthOf` 口径一致。
- 输出字节与布局不变；`fileStatusZone`/`joinStatusTokens`/`fitTokens` 等现有函数保留。

## Assumptions

- `TestRenderRowZoneWidthMatchesReference` 对多宽度/主题/图标/hover/选中逐字节对照旧 `renderRow` 验证。
