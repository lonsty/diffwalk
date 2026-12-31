# Spec Delta

## ADDED Requirements

### Requirement: diff 页 C 键复制当前行到剪贴板

diff 页 SHALL 接受 `C` 键把光标所在的代码行文本写出到系统剪贴板（OSC 52 序列，tmux 下走 DCS 透传），文本 MUST 是原始 diff 行内容（不含行号、装饰符、颜色与侧边栏填充）；光标位于 hunk 头、装饰行、空 diff 或越界行时 MUST NOT 写剪贴板，状态栏提示 `nothing to copy on this line`；成功时状态栏提示 `copied <path>:<line> (<n> chars)`（new 行优先，否则 old；n 为字符（rune）数）；文本为空时 MUST 不写剪贴板（不得清空）并提示 `nothing to copy on this line`。

#### Scenario: 复制新增行

- **WHEN** 光标位于新增代码行（new:2）且该行原始文本为 `TWO`，用户按 `C`
- **THEN** 剪贴板序列携带 `TWO`，状态栏提示 `copied a.txt:2 (3 chars)`

#### Scenario: 非代码行与空 diff

- **WHEN** 光标位于 hunk 头行或 diff 为空时按 `C`
- **THEN** 不写剪贴板，状态栏提示 `nothing to copy on this line`

#### Scenario: 合成行回退与侧边布局

- **WHEN** 没有原始 diff 文本（合成渲染行）时按 `C`，或在侧边布局下按 `C`
- **THEN** 复制 `parseDiffMeta` 截出的代码文本（不含行号与右侧空格填充）
