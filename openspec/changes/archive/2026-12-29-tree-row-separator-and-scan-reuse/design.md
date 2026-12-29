# Design

1. `renderRow` 中 `sep := fg(m.theme.Faint, " · ")`、`sepW := vw(sep)` 在 `len(tokens) > 0` 时总是执行。若 `len(tokens) == 1`（或 `from` 之后只剩一个 token），`statusZoneJoin` 不会调用 `sep`，`fitStatusTokenFrom` 中 `(len-1)*sepW = 0`，故 `sepW` 值无关；`sep` 字符串也未使用。把两者移入 `if len(tokens) > 1` 分支，并传默认空串/0 给单 token 路径：
   - `statusZoneJoin(tokens, from, sep, sepW)` 当 `from >= len(tokens)-1` 时不使用 `sep`（已如此）。
   - `fitStatusTokenFrom` 仅 `len>1` 时使用 `sepW`。
   - 计算 `zoneFull` 前判断 `len(tokens) > 1`；单 token 时直接用 `tokens[0].text`/`.w`。
   注意保留 `sep` 对 `zoneFullW` 的影响：`len>1` 时才需要。
2. 名称宽度：`nameW := zoneWidthSimple(name)` 已有。`clip` 后 `nameW = zoneWidthSimple(name)` 保留（输出可能变短）。
3. 通过 `TestRenderRowZoneWidthMatchesReference`、`TestRenderRowStatusTokensMatchReference`、`TestViewTreeMatchesTrimmedScaffold` 验证字节一致。
