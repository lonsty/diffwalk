# Design

- 状态区由固定词（`✓`、`low`、`bin`/`A`/`D`/`?`、`+N -M`、评论计数 `<icon> N/N` 与 ` !N`）和分隔符 `fg(Faint, " · ")` 组成，全部 rune 属于 `simpleWidthRune`（新增补充私用区后包含评论图标 U+F0189），因此 `widthOfSimple` 返回 `simple=true` 且宽度与 `vw` 一致。
- `zoneWidthSimple`：`widthOfSimple` 一次扫描；若 `simple=false` 回退 `vw`，语义与旧 `vw` 完全一致。
- `rightAlignWidth(zone, zoneW, limit)` 用已知 `zoneW` 计算 padding，不再重复 `widthOf`；裁剪（`trimWidth`）后宽度按 builder 口径 `widthOf` 重算，保持 `l.w` 与输出列位置一致。
- 以 `width_simple_flag_test.go`、`render_hot_path_test.go`、`zone_width_test.go` 验证宽度语义与输出字节不变。
