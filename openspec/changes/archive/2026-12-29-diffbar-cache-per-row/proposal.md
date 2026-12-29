# Proposal: 文件树状态区与改动条按内容缓存文本

## Why

`renderRow` 每帧对每个可见文件行重新计算：

- `fileStatusZone(f)`：拼接 reviewed 标记、comment 计数、low-attention、`statOf(f)` 等带样式字符串，并在 reviewed/low 时 `stripANSI` 再 `faint`；
- `diffBar(f, width)`：按 `maxChange` 与 `width` 计算 `+`/`-` 条并包颜色，reviewed/low 时 `stripANSI` 再 `faint`。

pprof 显示 `fileStatusZone` ≈ 7%（`statOf` 占其大半）、`diffBar` 也在 `renderRow` 内；这些文本只依赖文件条目（Reviewed/LowAttention/Added/Deleted/Status/Path 的评论计数）、主题与宽度/`maxChange`，与滚动位置无关。成熟文件树（ranger/ncdu/btop 静态行段）会缓存行的静态前缀/后缀，只按可见行拼接。

## What Changes

- `diffBar` 的 `stripANSI(bar)` 在 reviewed/low 时把刚拼好的 `fg(Added, "+++")` 字符串再 `stripANSI`（分配 + 扫描）后重新 `faint`。改为直接用纯文本构造并在需要时 `faint`（`strings.Repeat("+", plus)` / `"-"`）避免 stripANSI 分配与扫描。
- `fileStatusZone` 的 `statOf` 结果在 reviewed/low 时同样 `stripANSI` 后 `faint`；`statOf` 已返回 plain 宽度，改为返回可复用的纯文本或让 `statOfPlain` 提供未着色文本，`faint` 直接包裹纯文本。
- 缓存 key：按「渲染输入」（块式缓存按内容+宽度+主题+Reviewed/LowAttention/评论计数/maxChange）或先做上面两步消除 stripANSI 热路径。

## Capabilities

### New Capabilities

（无）

### Modified Capabilities

- `terminal-ui`: 文件树行的状态区与改动条避免对已着色文本做 `stripANSI` 再重新着色，改为直接用纯文本构造；显示与宽度不变。
