# Design

## Context

`fuzzyScore(s, query)` 通过 `strings.IndexRune(low[pos:], qr)` 查找每个查询字符，`pos = abs + 1` 以 byte 推进，`score += abs` 用 byte 偏移计分。ASCII 分支名（绝大多数）工作正常；非 ASCII 名称中 `pos` 落入多字节序列内部时，`IndexRune` 在截断后的非法 UTF-8 上行为不可靠，`score` 也失真。

## Goals / Non-Goals

**Goals:**

- 按 rune 位置匹配与计分，非 ASCII 与 ASCII 分支名一致工作。

**Non-Goals:**

- 不改变匹配规则本身（有序子序列、大小写不敏感、earlier/contiguous 优先代价）。
- 不引入新的模糊匹配依赖。

## Decisions

- 决定：把 `s`/`query` 转为小写 rune 切片（`[]rune(strings.ToLower(...))`），在 rune 切片上按索引遍历：对每个 query rune 从 `pos` 开始线性查找，`pos = abs + 1`，`score += abs`，不连续加 4。代价函数与原实现同构（位置 + 间隙），仅把 byte 下标换成 rune 下标。
- 备选：保留 byte 索引但用 `utf8.RuneLen` 修正推进 → 得分仍按 byte，排序对不同字符长度不公平；直接用 rune 切片更简单一致。

## Risks / Trade-offs

- [性能] → 分支列表规模小（几十到几百条），rune 切片转换成本可忽略；可复用 `[]rune` 而非逐字节扫描。

## Open Questions

（无）
