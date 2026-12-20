# Proposal

## Why

diff 页搜索无匹配时，页脚只显示 `0/0`，用户容易以为搜索仍在处理或没有生效；现有规范要求“页面显示无匹配提示”，但实际只体现在尾部的 `0/0`，反馈不够明确。成熟编辑器（Vim/less/fzf）会在搜索无结果时明确提示 “No matches”。

## What Changes

- diff 搜索查询非空且无命中时，页脚尾部以明确文案显示无匹配（如 `no match` 或 `/query no match`），输入中和保留查询状态都可见；状态栏不弹临时提示，避免覆盖键位提示。
- 有匹配时保持现有 `/<query>  i/n` 读数。
- 清空查询后无匹配提示消失。

## Capabilities

### New Capabilities

（无）

### Modified Capabilities

- `diff-viewer`: diff 内搜索无匹配时显示明确的无匹配提示。

## Impact

- `internal/ui/pagespec.go`: diff 页尾部搜索读数。
- 测试：无匹配搜索尾部提示与清除后恢复。
