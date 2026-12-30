# Proposal: diff 页代码行选择/悬停背景在非匹配行快速返回，避免无谓的 applyBg 扫描与分配

## Why

`applyBg` 在选中/悬停行上要重写整行 SGR，以在 delta 的颜色重置后重新声明背景；`withHover` 对未选中且未悬停行直接返回原串，是零成本路径。`BenchmarkViewDiff` 当前每帧 35 allocs，其中 `applyBg` 占了主要部分，原因是即使行内没有任何 SGR 序列（纯文本行、无 delta 颜色），`applyBg` 仍会分配 builder、扫描整行并写入背景前缀/后缀——对纯文本行来说等价于直接 `open + line + "\033[49m"` 一次拼接即可，无需逐字节扫描。成熟渲染器（如 delta/lazygit）对无颜色行只做一次包裹。

## What Changes

- `applyBg` 增加快速路径：若行内不含 `'\033'`（无任何转义序列），直接用预分配 builder 写出 `open + line + "\033[49m"`（与旧循环输出逐字节一致：旧循环无转义时原样拷贝每个字节再追加 `\033[49m`），跳过逐字节 `line[i]=='\033'` 判定循环。
- 更一般地：保留原扫描循环，但先检测是否存在 `\033[` 序列；若不存在则走快路径。含 ESC 但非 CSI 的行（极罕见）仍走慢路径以保持行为一致。
- 新增对照测试：`TestApplyBgPlainLineFastPathMatchesReference`（复制旧实现为参考，覆盖纯 ASCII 行、含空白、含非 ASCII UTF-8 但无 ESC 的行、空行），逐字节比较；保留 `strip_bg_params_test.go` 现有测试；benchmark `BenchmarkApplyBgPlain` 对比快/慢路径。

## Assumptions

- 快路径只针对无任何 `\033` 的行；输出与旧实现完全一致（空行也得到 `open + "\033[49m"`，同旧实现）。
- 不必改变 `applyBg` 的签名或调用点。
