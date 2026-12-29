# Proposal

## Why

ref picker 的分支过滤 `fuzzyScore` 把 `strings.IndexRune` 返回的 byte 下标当作 rune 位置推进和计分：对非 ASCII 分支名（中文、emoji、重音字符），`pos` 可能落在多字节字符中间，`low[pos:]` 截断 rune，导致漏匹配或匹配错位；得分也按 byte 偏移计算，排序与 ASCII 分支名不一致。成熟模糊查找（fzf、peco）都按 rune 推进并按 rune 位置打分。

## What Changes

- `fuzzyScore` 改为按 rune 切片推进：精确匹配、连续性与位置计分都基于 rune 位置。
- 补充非 ASCII 分支名的回归测试（匹配成功、顺序约束、排序一致）。

## Capabilities

### New Capabilities

（无）

### Modified Capabilities

（无；本 change 通过 `terminal-ui` 的 ADDED 需求补充 ref picker 分支模糊过滤对非 ASCII 分支名的要求）

## Impact

- 代码：`internal/ui/picker.go`（`fuzzyScore`）。
- 测试：`internal/ui/ui_test.go`（`TestFuzzyScore`）与 `internal/ui/model_test.go`（`TestPickerFuzzySearch`）扩充非 ASCII 用例。
- 不影响其他模块与 CLI。
