# Spec Delta

## ADDED Requirements

### Requirement: diff 页数字键复制锚点与文件路径
diff 页 SHALL 支持 `1` 复制当前行代码文本（等同 `C`）、`2` 复制当前锚点
`<path>:<line>`（行号优先 new，否则 old）、`3` 复制当前文件路径 `<path>`；
不可复制（hunk 头、空 diff、无文件）时 MUST 显示 notice 且不写剪贴板；
无变化行内容的空文本 MUST NOT 写入 OSC 52（避免清空剪贴板）。

#### Scenario: 复制锚点与文件路径
- **WHEN** 在 diff 页选中文件 a.txt 的新增行 2 后按 `2`，再按 `3`
- **THEN** 剪贴板依次收到 `a.txt:2` 与 `a.txt`，notice 报告复制的文本

#### Scenario: hunk 头不可复制
- **WHEN** 光标位于 hunk 头行时按 `2`
- **THEN** notice 为 `nothing to copy on this line`，不写剪贴板
