# Proposal: 状态区 token 宽度随构造记录并复用于 join/fit/rightAlign

## Why

`renderRow` 每行对状态区执行多次整区/逐 token 测宽：`joinStatusTokens` 拼接后 `zoneWidthSimple(zoneFull)` 整区扫描；窄宽度时 `fitTokens` 对每个 token 重新扫描并复用整区重拼；`rightAlign` 再测一次。`BenchmarkTreeView` CPU profile：`widthOfSimple`/`plainASCII8`/`vw` 合计 ~34%，`renderRow` 内多处重复扫描同一 token。token 文本在构造时就已确定，可在构造时记录宽度并复用于拼接、fit 和右对齐，去掉重复扫描。

## What Changes

- 新增内部类型 `statusToken{text, w}` 与 `model.appendStatusTokens(dst, f) []statusToken`（构造 token 时记录 `zoneWidthSimple(tok)` 宽度）；保留 `fileStatusZone` 作为薄包装（供测试/其它调用者）。
- `statusZoneJoin(tokens, from, sep, sepW)` 返回 `(joined, width)`：宽度 = 各 token 宽度和 + (n-1)*sepW；若任一 token `simple=false`（`widthOfSimple` 判定）则对拼接串 `vw` 校正，与旧 `vw(zoneFull)` 一致。
- `fitTokens` 按记录宽度求和并丢弃前缀，无需逐 token 重扫；`fitStatusTokenFrom` 内部实现供 `renderRow` 使用。
- `renderRow` 使用 `statusTokens`/记录宽度完成整区宽度、fit 与右对齐（新增 `rightAlignWidth` 复用宽度）；不再对整区重复 `vw`/`widthOf`。
- 输出字节、布局与现有测试行为不变。

## Assumptions

- 以新增参考测试对多宽度/主题/图标/hover/选中逐字节对照旧 `renderRow` 验证；`BenchmarkTreeView` 耗时与分配下降。
