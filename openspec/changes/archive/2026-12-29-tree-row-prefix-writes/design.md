# Design

- 分隔符：`fg(m.theme.Faint, " · ")` 的可见文本固定为 `" · "`（3 列）。`appendStatusTokens` 与 `renderRow` 都用到它；在 `renderRow` 内计算一次 `sep` + `sepW`（`vw(sep)`，`vw` 简单路径很快；或直接 `3` 并注明），并传给 `statusZoneJoin`。保持每次行渲染只算一次（当前已是每行一次）。
- `fg(color, text)` 是 `open + text + "\033[39m"`（open 为空时返回 text）。对固定文本 token：
  - `fg(Reviewed, "✓")`、`fg(LowAttention, "low")` 等可改为 `open+...+reset` 的小 helper，但字符串仍需要拼接成 token 的 `text`（因为 token 需整体存储和测量），无法避免该分配；不过可减少 `makeStatusToken` 中的重复扫描——改为构造 token 时直接带上文本宽度（文本是已知常量 + 样式前缀宽度 0）。实现：`makeStyledToken(open, text, reset, plainW)` 直接构造 `text` 与 `w`，不调用 `widthOfSimple`。
  - 注释计数 token 含变长数字：`w` 仍可计算（图标宽度 1 + 空格 + 数字位数等），或使用 `widthOfSimple`（短串扫描成本小）。
- `lineBuilder.addColored` 直写已存在。新增 `addBoldColored(c, s)`：写 `\033[1m` + open + s + `\033[39m` + `\033[22m`。注意旧 `bold(fg(c,s))` = `"\033[1m" + fg(c,s) + "\033[22m"`，与 `open+s+reset` 顺序一致，字节相同。
- `diffBar` 写入：`diffBar` 计算 plus/minus（算法不变）；新增 `addDiffBar(l *lineBuilder, f, width, barW)` 直接向行 builder 写入：
  - 非 dimmed：plus>0 时 `addColored(Added, plusText)`，minus>0 时 `addColored(Deleted, minusText)`；
  - dimmed：`add(faint(plusText+minusText))`（与旧输出一致）；
  - 行尾 `b.padTo(width - 1 - barW)` 后再 `fill(bar, barW)`：`fill` 补空格到 `barW` 列。已知 `barLen`（plus+minus），若 `barLen < barW` 需补 `barW-barLen` 个空格 —— 通过 `b.padTo(b.Width()+barLen+(barW-barLen))` 等价于 `b.padTo(b.Width()+barW)`？原 `b.add(fill(bar, barW))` 后 builder 宽度增加 `barW`（若 bar 宽 < barW，fill 补足到 barW；若 bar 宽 == barW 不变）。所以可直接写入 bar 后 `b.padTo(b.Width()+barW-barLen)`。注意 `barLen` 与 `widthOf(barText)` 相等（ASCII +/-）。
  - 然后注意 `b.Width()` 与 `lineBuilder.needsVW`：diffBar 文本为 ASCII，simple。
- 名称宽度：`nameW, simple := widthOfSimple(name)`；若 `!simple` 用 `vw(name)`。clip 后重算同理。注意旧 `vw(name)` 与 `widthOfSimple+fallback` 等价（`width_simple_flag` 测试覆盖）。
- 注意 `b.addColored(iconColor, m.iconForFile(f.Path))` 已直写；`statusColor` 用 `string(st)+" "` 分配一个 2 字节串（不可避免的转换？`string(st)+" "` 可用固定两字节数组/switch 常量避免分配：`statusLetterSpace(st)` 返回预定义字符串常量）。

验证：参考对照测试（`refRenderRowZoneWidth`）覆盖多状态、多宽度逐字节一致；benchmark 对照。
