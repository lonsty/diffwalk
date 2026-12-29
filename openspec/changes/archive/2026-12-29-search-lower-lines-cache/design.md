# Design

## Context

`searchState` 有 `searchSpans map[int][][2]int`。`refreshSearch(moveToHit)` 遍历 `m.diffPlain`，每行 `strings.ToLower(pl)`，命中后 `matchSpans([]rune(low), qRunes)`。`diffPlain` 在 `applyDiffLoaded` 计算并在 closeDiff/openDiff/diffLoaded 错误路径清空。

## Goals / Non-Goals

**Goals:**

- 每次查询变化只做 rune 序列子串匹配，不再对每行 `ToLower` 和 `[]rune` 转换。
- 输出与旧实现完全一致。

**Non-Goals:**

- 不改搜索交互/高亮样式/跳转逻辑。

## Decisions

- 在 `searchState` 增加 `diffLower [][]rune`（可空），在 `applyDiffLoaded` 时构建（或者惰性在首次 `refreshSearch` 时按 `len(diffPlain)` 与来源缓存构建）。因为它依赖 diffPlain，构建放在 `applyDiffLoaded` 最直接；但直接测试构造 `diffPlain` 的路径需要 fallback：`refreshSearch` 检查 `diffLower == nil || len(diffLower) != len(diffPlain)` 时现场构建（一次性），并缓存。
- 子串匹配：`matchSpans(low, qRunes)` 本身是 rune 扫描；先做是否含子串可以用 `runesContains(low, qRunes)` 或直接 `matchSpans` 取第一段判断命中（matchSpans 已返回 spans，空即未命中）。用 matchSpans 一次调用同时得到命中与 span，避免 Contains+matchSpans 两次扫描（旧代码 Contains 只用于早跳，结果一致）。
- 在 `applyDiffLoaded`/清空点同步清空 `diffLower`，避免持有旧内容。

## Risks / Trade-offs

- [内存] → 每行一份 rune 切片，与 diffPlain 同量级（一个文件）。
- [diffLower 与 diffPlain 不同步] → 长度检查 + 清空点覆盖；测试覆盖重载/切文件。
