# Proposal: 差异页空内容检查复用纯文本行

## Why

`viewDiff` 每帧对 `m.diffLines` 全部行重复执行 `stripANSI` + `TrimSpace` 判定差异是否为空（`no changes in this file` 空态）。差异行内容加载后不变，逐帧剥 ANSI 是每帧 O(行数) 的重复转换；成熟 TUI（如 lazygit、delta 集成）在加载时缓存纯文本判定状态。`m.diffPlain` 已在 `applyDiffLoaded` 中一次性计算，可直接复用。

## What Changes

- 差异页空内容判定改为复用加载时计算的 `m.diffPlain`（纯文本行），不再每帧调用 `stripANSI`。
- 判定语义保持不变：没有任何非空行或仅 `(no changes)` 视为空；加载中/出错分支保持原样。
- `m.diffPlain` 缺失但 `m.diffLines` 非空（测试直接构造模型）时按原逻辑回退，保证渲染结果一致。

## Capabilities

### New Capabilities

（无）

### Modified Capabilities

- `diff-viewer`: 差异页空内容判定复用预计算的纯文本行，渲染结果与逐帧剥离一致。
