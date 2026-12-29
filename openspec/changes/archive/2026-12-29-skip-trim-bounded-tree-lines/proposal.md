# Proposal: 树页行构造时限宽并跳过 scaffold 的二次 trimWidth

## Why

`scaffoldLines` 对每一页的每一行都调用 `trimWidth(ln, m.width)`（整行 `widthOf` 扫描）；树页每行由 `renderRow` 构造（`StringPadded(width)` 补齐至 width）再被 `scaffoldLines` 完整扫描一次。CPU profile 中 `trimWidth` 的 `widthOf` 占比 ~18%。同时，树页存在溢出缺陷：`renderRow` 在无状态 token 路径下只裁剪名称不裁剪整行、`treeRootLine` 状态未加载时 `fill(root, w)` 不裁剪——窄终端会换行破坏帧。

## What Changes

- `renderRow` 输出前保证宽度不超过 `width`：构造宽度 tracked 大于 width 时 `trimWidth` 截断，否则保持 `StringPadded(width)`；效果覆盖窄宽度/无状态 token/长目录名等路径。
- `treeRootLine` 的 `!statusOK` 分支先 `trimWidth(root, w)` 再 `fill`。
- 新增 `scaffoldLinesBounded`（或给 `scaffoldLines` 加内部 trim 开关）：树页 `viewTree` 使用不重复 `trimWidth` 的组装路径；其余页面保持原 `trimWidth` 行为。
- 树页每行保证已限宽，跳过二次扫描后输出逐字节不变；同时修复窄宽度溢出。

## Assumptions

- 以现有页眉/树/宽度测试与新增 `viewTree` 对照测试验证输出逐字节一致、宽度不超过终端宽度。
