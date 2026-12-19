# Spec Delta

## MODIFIED Requirements

### Requirement: 人工重新挂载 outdated 评论
系统 SHALL 在 diff 页提供 `m` 键进入 outdated 评论处理模式，逐条展示当前文件 outdated 评论（ID 数字顺序，含已解决评论）：底部信息卡 MUST 显示当前评论的 ID、序号 `i/n`、原行标签、原代码引用与正文；任何定位到可评论行的操作（键盘移动或鼠标单击）MUST 进入预挂载并在目标行下方显示预览卡，`Enter` MUST 把当前评论重挂到预挂载目标行并恢复 active、持久化，目标行已有其他评论时 MUST 拒绝并保持模式；`s`/`Tab` MUST 跳过并切下一条、`S`/`Shift+Tab` 切上一条，`x` MUST 切换当前评论的 resolved 状态，`d` MUST 经二次确认后删除当前评论；挂载、解决或删除成功后 MUST 自动加载下一条剩余 outdated 评论，没有剩余时退出模式；`Esc` MUST 取消预挂载或退出模式；模式期间 `Enter` MUST NOT 打开评论编辑器，其他页面快捷键 MUST NOT 触发普通操作；当前文件没有 outdated 评论时按 `m` MUST 提示且不进入模式。

#### Scenario: 重新挂载到新的代码行
- **WHEN** 当前文件有一条未解决 outdated 评论，用户按 `m` 后把光标移到新的可评论行并按 `Enter`
- **THEN** 该评论锚定到目标行并恢复 active，操作提示显示重新挂载后的行，评论卡片显示在目标行下方

#### Scenario: 目标行已有评论
- **WHEN** 重新挂载时目标行已存在另一条评论并按 `Enter`
- **THEN** 系统拒绝重新挂载并提示，原 outdated 评论保持不变，模式保持

#### Scenario: 取消重新挂载
- **WHEN** 模式中用户按 `Esc`（无预挂载状态）
- **THEN** 退出模式，评论锚点与 active/outdated 状态不变

#### Scenario: 没有 outdated 评论时进入
- **WHEN** 当前文件没有未解决 outdated 评论时用户按 `m`
- **THEN** 系统提示没有可处理的评论，不进入模式

#### Scenario: 模式内快捷键隔离
- **WHEN** 模式打开时用户按 `i`、`y`、`Y` 或 `z`
- **THEN** 这些按键不触发编辑、导出、发送或折叠操作，只能移动光标、处置当前 outdated 评论或取消

#### Scenario: 底部信息卡展示原评论
- **WHEN** 用户按 `m` 进入模式
- **THEN** diff 视图底部显示当前评论信息卡，包含评论 ID、序号、原行标签、原代码引用行与完整评论正文

#### Scenario: 确认后自动推出下一条
- **WHEN** 当前文件有两条未解决 outdated 评论，用户按 `Enter` 挂载第一条
- **THEN** 第一条恢复 active 并持久化，底部信息卡立即切换为第二条评论，仍停留在模式中

#### Scenario: 完成最后一条后退出模式
- **WHEN** 当前文件最后一条未解决 outdated 评论被成功挂载、解决或删除，且没有其他已解决 outdated 评论可处理
- **THEN** 系统退出模式并给出结果提示

#### Scenario: 跳过与循环切换
- **WHEN** 模式中有多条未解决 outdated 评论时用户按 `s`/`Tab`（或 `S`/`Shift+Tab`）
- **THEN** 当前评论保持不变，信息卡切换到下一条（或上一条），到达首尾时循环

#### Scenario: 标记为已解决
- **WHEN** 用户在模式中对当前未解决 outdated 评论按 `x`
- **THEN** 该评论 `Resolved` 置为 true 并持久化，不再计入 `!N`/`outdated` 计数，但保留在模式循环中并沿用现有已解决样式（绿色 `✓ resolved`）显示，随后选中下一条

#### Scenario: 删除 outdated 评论
- **WHEN** 用户在模式中对当前 outdated 评论按 `d` 并再次按 `d`
- **THEN** 该评论被删除并持久化，随后加载下一条或退出模式；第二次按键不是 `d` 时取消删除并保持当前评论

## ADDED Requirements

### Requirement: outdated 模式统一预挂载挂载路径
outdated 评论处理模式中，系统 SHALL 统一键盘与鼠标的挂载路径：任何定位到可评论行的操作（键盘 `↑↓`/`j k`/分页/`g G` 移动或鼠标单击）MUST 进入预挂载并在该行下方显示预览卡；`Enter` MUST 始终确认挂载当前预挂载目标；双击可评论行 MUST 等价于「定位并确认」，直接挂载；光标落到不可评论行或已有其他评论的行时 MUST 清除预挂载并回到底部信息卡并提示原因；`Esc` 在预挂载状态 MUST 只取消预挂载，在无预挂载时 MUST 退出模式；已解决（resolved）outdated 评论 MUST NOT 被挂载或预挂载（拒绝并提示）。

#### Scenario: 键盘移动进入预挂载
- **WHEN** 模式中用户按 `j` 或 `k` 把光标移到可评论行
- **THEN** 该行下方显示虚线预挂载预览卡、底部信息卡隐藏；按 `Enter` 挂载到该行

#### Scenario: 鼠标单击与键盘移动一致
- **WHEN** 模式中用户单击一个可评论行
- **THEN** 光标移到该行并进入预挂载（预览卡显示、信息卡隐藏），与键盘移动结果一致

#### Scenario: 双击直接挂载
- **WHEN** 模式中用户双击一个可评论行
- **THEN** 等价于定位到该行并确认预挂载，当前评论直接挂载到该行

#### Scenario: 光标落到不可评论或已占用行
- **WHEN** 预挂载状态下光标移动到不可评论行或已有其他评论的行
- **THEN** 预挂载清除、底部信息卡恢复显示并提示拒绝原因，模式保持

#### Scenario: 已解决评论不可挂载
- **WHEN** 当前评论已标记为 resolved 且用户按 `Enter` 或双击
- **THEN** 系统拒绝挂载并提示该评论已解决，不改变评论状态，模式保持

### Requirement: 已解决 outdated 评论留在模式循环中
outdated 评论处理模式的循环列表 MUST 包含当前文件所有 outdated 评论（已解决与未解决，按 ID 数字顺序）；进入模式时 MUST 优先选中第一条未解决 outdated 评论（若全部已解决则选中第一条已解决）；已解决评论的信息卡 MUST 沿用现有已解决样式（绿色 `✓ resolved` 标记 + 暗色行号标签，卡片配色与其他评论一致，不新增特殊只读配色），表示已处理；在已解决评论上 `x` MUST 重新打开为未解决 outdated（持久化，恢复可挂载），`d` MUST 删除，`s`/`S` MUST 正常跳过切换；未解决 outdated 计数（树页 `!N`、diff 页 `K outdated`）MUST 仍只统计未解决评论，导出/发送 MUST 继续跳过已解决评论。

#### Scenario: 已解决评论保留在循环
- **WHEN** 模式中有 1 条未解决和 1 条已解决 outdated 评论，用户按 `s`
- **THEN** 循环在两条之间切换，已解决评论的信息卡沿用绿色 `✓ resolved` 已解决样式显示（与 active 已解决评论一致）

#### Scenario: 重新打开已解决 outdated
- **WHEN** 当前评论已解决 outdated，用户按 `x`
- **THEN** 该评论恢复未解决状态并持久化，重新计入 `!N`/`K outdated` 计数与未解决统计，样式恢复常规（可挂载）

#### Scenario: 进入模式优先未解决
- **WHEN** 当前文件同时存在已解决与未解决 outdated 评论，用户按 `m`
- **THEN** 模式首先选中 ID 最小的未解决 outdated 评论

#### Scenario: 只有已解决评论时进入模式
- **WHEN** 当前文件只有已解决 outdated 评论，用户按 `m`
- **THEN** 仍进入模式并选中第一条已解决评论（沿用已解决样式，绿色 `✓ resolved`），允许重新打开或删除
