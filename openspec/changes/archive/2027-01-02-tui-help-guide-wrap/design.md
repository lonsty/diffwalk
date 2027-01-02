# Design

## 决策

- 参考：k9s help overlay 顶部 sections guide、less `h`、现代 TUI 帮助页的目录换行约定（不截断目录项）；与本仓库 `KeymapUsageTextAt` 的 `sections:` 换行逻辑一致（`wrapHeading` 思路）。
- 指南行逻辑：`"sections: " + strings.Join(names, " · ")` 作为纯文本，按 `m.width` 用 `wrapTextLines` 换行；首行前缀 `sections: ` 用 Dim，续行缩进 `len("sections: ")` 个空格；分区名统一 Body。
- 换行按现有 `wrapTextLines` 词边界换行，词（分区名）本身不拆；极端窄宽度（<10）下仍以宽度为界不溢出。

## 边界

- 不改指南行的短标签集合与顺序。
- 不改帮助页其他行、跳转、搜索与 CLI help keys。
