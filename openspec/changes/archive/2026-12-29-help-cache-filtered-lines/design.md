# Design

## Context

`helpLines()` 每次从头遍历 `keymap` 过滤并调用 `helpEntryRows`（含 `wrapTextLines`），`helpNoMatch()` 又独立遍历两次；`viewHelp`、Hint、Tail、scrollHelp、updateHelp 在同一帧内多次调用这些函数。`helpQuery` 只在输入时变化，宽度只在 WindowSizeMsg 变化。

## Goals / Non-Goals

**Goals:**

- 同一 `(helpQuery, width)` 下帮助行只构建一次，行数/无匹配判定共用结果。

**Non-Goals:**

- 不改帮助内容、键位、包装或搜索匹配语义。
- 不缓存 keymap 输入文本（只有常量表）。

## Decisions

- 在 `frameState`（或帮助相关状态）增加缓存结构 `helpCache struct { valid bool; query string; width int; lines []string }`；`helpLines()` 先检查 `valid && query == strings.TrimSpace(m.helpQuery) && width == m.width`，命中返回缓存切片；否则计算并写入。所有改变 `helpQuery`/`width`/打开帮助的入口比较键即可失效，无需手工清空；`helpQuery` 写入口较多时由键比较兜底。
- `helpTotalLines()` 用 `len(m.helpLines())` 自然复用缓存；`helpNoMatch()` 也基于缓存行判断（或检查缓存行是否等于 no-match 文案集合，简单地在缓存结构中保存 `noMatch bool`）。
- 备选：只在 `viewHelp` 局部缓存 → 其他调用点仍重算；模型级缓存更一致。
- 注意 `helpLines` 返回的切片如果被调用方修改（目前都只读），返回缓存切片即可。

## Risks / Trade-offs

- [缓存与查询/宽度不同步] → 缓存键包含 query 和 width，比较即失效；主题影响样式，当前帮助行不含主题色名？no-match 行含颜色字符串，而颜色由 m.theme 决定 —— 缓存键需加主题标识或以 m.theme 值比较。可在键中加入 `m.theme.Name` 或比较 `m.theme` 结构体（可比较）。`m.theme` 是值类型 Theme，含字符串字段，直接可比较。
- [TestMain 全局主题] → 测试修改 m.width/helpQuery 后键变化，重算。

## Open Questions

（无）
