# Proposal: 状态区令牌宽度增量计算并复用已拼接的状态区

## Why

`renderRow` 的右侧状态区处理对同一组令牌反复拼接和测宽（pprof：`renderRow` 约 50% 累计 CPU、`fileStatusZone`/`joinStatusTokens`/`vw` 在热路径）：

1. `zoneFull := m.joinStatusTokens(tokens)` 后 `vw(zoneFull)` 测宽；
2. `fitTokens` 每丢弃一个令牌就重新 `joinStatusTokens(tokens)` 再 `vw`（n 个令牌最坏 n 次拼接 + n 次测宽）；
3. 裁剪后再次 `joinStatusTokens(tokens)` 并 `vw(zone)`。

成熟 UI 行渲染器在令牌列表上增量计算宽度（每个令牌宽 + 分隔符宽），而不是每步拼整串再测；未被裁剪时直接复用已拼好的状态区字符串。

## What Changes

- `fitTokens` 改为增量宽度算法：预先算分隔符宽度 `vw(fg(theme.Faint, " · "))` 与各令牌宽度之和，逐次丢弃首令牌时减去其宽度与分隔符宽度，不再每步 `joinStatusTokens` + `vw`。
- `renderRow` 只计算一次 `zoneFull` 与 `zoneFullW`；若 `fitTokens` 未改变令牌数量，直接复用 `zoneFull` 与 `zoneFullW`（跳过第二次拼接与测宽）；仅当令牌被裁剪时才重新拼接一次并测宽。
- 输出与宽度逐项与旧实现一致（由 `TestRenderRowMatchesVwReference` 等对照测试覆盖）。

## Capabilities

### New Capabilities

（无）

### Modified Capabilities

- `terminal-ui`: 文件树行状态区裁剪按令牌宽度增量计算并复用未裁剪时的拼接结果；行输出不变。
