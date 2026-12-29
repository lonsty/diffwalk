# Design

现状 `renderRow`：

1. `tokens := m.fileStatusZone(f)`；
2. `zoneFull := m.joinStatusTokens(tokens)`；`zoneFullW := zoneWidthSimple(zoneFull)`；
3. `zoneLimit, barW, hasSlot := treeRowRightEdge(width, b.Width())`；
4. `bw := b.displayWidth()`；`avail := zoneLimit - bw - zoneFullW - 1`；`nameW := vw(name)`；`clip(name)` 若过宽；`kept := m.fitTokens(tokens, zoneLimit-bw-nameW-1)`（fitTokens 内部逐 token `vw`）；
5. 若丢弃 token：`zone = joinStatusTokens(kept)`、`zoneW = zoneWidthSimple(zone)`；
6. `b.addColored(nameColor, name)`；若 `zone != ""` 且 `avail := zoneLimit - b.displayWidth() - 1 > 0`：`zoneW > avail` 时 `trimWidth` 并 `zoneW = widthOf(zone)`；`b.rightAlignWidth(zone, zoneW, zoneLimit)`。

问题：步骤 2/4/5 对同一批 token 宽度重复扫描；步骤 4 的 `fitTokens` 内部又重新测每个 token；简单区间 `widthOfSimple` 本身仍是逐字节 scan。

设计：

- `statusToken` 在 `statusTokens` 构造时算一次 `widthOfSimple`（若 `!simple` 再 `vw` 校正），记录 `text`、`w`、`simple`。
- `sep := fg(m.theme.Faint, " · ")`、`sepW := vw(sep)` 在 `renderRow` 每次渲染求一次（或按 theme 缓存：theme 在 session 中基本不变，可用一个小缓存但此处每行一次 `vw` 代价可接受；如性能不足再缓存）。
- `zoneFullW` 用 `statusZoneWidth(tokens, sepW)`（全 simple 时 sum+(n-1)*sepW；否则对 join 结果 `vw` 校正——仅非简单 token 时发生）。
- `fitStatusTokens` 用记录宽度从头部丢，规则与 `fitTokens` 完全一致（`len>1 && total>avail` 才丢）。
- `joinStatusTokensW(tokens)` 用单 `strings.Builder` 写 `sep` 与 token text，返回宽度（simple 求和；否则 `vw(joined)`）。
- `renderRow` 右对齐：已知道 `zoneW`；`rightAlignWidth(zone, zoneW, zoneLimit)`。窄截断分支保留 `trimWidth` + `widthOf` 重算。
- `addColored(nameColor, name)` 不变。

验证：`zone_width_test.go` 旧 `renderRow` 参考实现逐字节对照；`fitTokens`/`joinStatusTokens` 现有测试不变；`BenchmarkTreeView` 对比。
