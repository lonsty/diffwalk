# Proposal

## Why

仓库选择页在 `/` 过滤后，header 仍显示未过滤的总数（例如过滤到 1 个仓库时标题仍是 `6 repos`），与正文过滤结果和页脚计数不一致，用户无法从标题判断过滤命中数量；这是与树页/ref picker 过滤反馈不一致的小缺陷。

## What Changes

- 仓库选择页标题在过滤生效时 MUST 显示匹配仓库数（如 `1/6 repos` 或 `1 repo (of 6)`），未过滤时保持 `N repos`；组目录的 RepoCnt 也应按过滤后的子节点显示。
- 同步规格与测试。

## Capabilities

### New Capabilities

无。

### Modified Capabilities

- `repo-picker`: 过滤后标题与组计数反映匹配仓库数量。
