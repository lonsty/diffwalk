# Proposal: 状态区分隔符按需构造并复用名称扫描结果

## Why

`renderRow` 每行都 `sep := fg(Faint, " · ")` 与 `sepW := vw(sep)`（拼接分配 + 扫描），即便该行没有状态 token 或只有一个 token（大多数行如此）；而 `statusZoneJoin` 只有在 `from < len(tokens)-1` 时才真正写入分隔符。同时名称宽度在剪切前 `zoneWidthSimple(name)`、剪切后再次 `zoneWidthSimple(name)`、且 `clip` 内部又 `vw(s)` 一次，完整宽度行通常只走一次但裁剪行会扫三次。`BenchmarkTreeMove` CPU profile 中 `renderRow` 占 ~50%，其中 `sep`/`vw` 与重复扫描仍可省。

## What Changes

- 分隔符 `sep`/`sepW` 延迟到确实需要拼接两个及以上 token 时才构造并测量（把懒初始化放在 `renderRow` 内，或将 `sep` 构造移到 `statusZoneJoin` 调用点前，条件为 `from < len(tokens)-1`）；`testTokensSimple` 等保持。
- 名称宽度：用 `widthOfSimple(name)` 一次得到宽度与 simple；若需 `clip`（`avail < nameW`），`clip` 内再次测宽以决定截断位置——为避免重复扫描，改为仅当 `avail < nameW` 调用 `clip`（现有行为），并缓存 `nameW` 作为后一次使用；不再在 clip 后再调用 `zoneWidthSimple(name)`（`clip` 输出宽度为 `avail` 或更小，但后续 fit 计算用的是 `vw(name)`，需保留 clip 后 `vw(name)` 语义；由于 `clip` 用 `ansi.Truncate(s, width, "…")`，结果宽度 ≤ width，`vw` 需实际测一次，保留）。
- 输出字节与参考对照测试一致。

## Assumptions

- 以参考 `renderRow` 对照测试（`zone_width_test.go`、`status_token_width_test.go`、`view_tree_bounded_test.go`）逐字节验证；benchmark 改善。
