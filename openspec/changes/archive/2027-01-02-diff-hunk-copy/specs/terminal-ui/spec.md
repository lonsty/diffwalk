# Spec Delta

## ADDED Requirements

### Requirement: diff 页复制 hunk 与整文件原始 diff
diff 页 SHALL 支持 `H` 复制光标所在 hunk 的原始 unified diff（光标在 `@@` 头行时
即该 hunk；从 `@@` 头到下个 `@@` 之前，无 delta 装饰/折行/行号，不含文件头）与
`D` 复制当前文件的完整原始 diff（`diff --git` 起）；光标在首个 hunk 头之前、
无原始 diff 或无文件时 MUST 显示 notice 且不写剪贴板。

#### Scenario: 复制当前 hunk 与完整 diff
- **WHEN** 在 diff 页光标位于某 hunk 的增删行上按 `H`，再按 `D`
- **THEN** 剪贴板依次收到该 hunk 的原始 `@@...` 文本与完整原始 diff，notice 报告字符数

#### Scenario: 光标不在 hunk 内
- **WHEN** 光标位于首个 hunk 头之前或空 diff 时按 `H`
- **THEN** notice 为 `nothing to copy in this hunk`，不写剪贴板

#### Scenario: 光标在 hunk 头行
- **WHEN** 光标位于某个 `@@` 头行上按 `H`
- **THEN** 复制该 hunk 的原始文本（含该 `@@` 头）
