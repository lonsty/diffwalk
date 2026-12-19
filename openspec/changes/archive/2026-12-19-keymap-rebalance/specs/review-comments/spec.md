# Spec Delta

## MODIFIED Requirements

### Requirement: 人工重新挂载 outdated 评论
系统 SHALL 在 diff 页提供 `m` 键进入 outdated 评论处理模式，逐条展示当前文件 outdated 评论（ID 数字顺序，含已解决评论）：底部信息卡 MUST 显示当前评论的 ID、序号 `i/n`、原行标签、原代码引用与正文；任何定位到可评论行的操作（键盘移动或鼠标单击）MUST 进入预挂载并在目标行下方显示预览卡，`Enter` MUST 把当前评论重挂到预挂载目标行并恢复 active、持久化，目标行已有其他评论时 MUST 拒绝并保持模式；`}` MUST 跳过并切下一条、`{` 切上一条，`x` MUST 在当前条上切换 resolved 状态并**留在当前条**（不跳转、不退出模式），`d` MUST 经二次确认后删除当前评论；只有 `Enter` 挂载与 `d` 删除使当前评论离开 outdated 列表，成功后 MUST 自动加载下一条剩余 outdated 评论，没有剩余时退出模式；`Esc`/`q` MUST 取消预挂载或退出模式；模式期间 `Enter` MUST NOT 打开评论编辑器，其他页面快捷键 MUST NOT 触发普通操作；当前文件没有 outdated 评论时按 `m` MUST 提示且不进入模式。

#### Scenario: 重新挂载到新的代码行
- **WHEN** 当前文件有一条未解决 outdated 评论，用户按 `m` 后把光标移到新的可评论行并按 `Enter`
- **THEN** 该评论锚定到目标行并恢复 active，操作提示显示重新挂载后的行，评论卡片显示在目标行下方

#### Scenario: 目标行已有评论
- **WHEN** 重新挂载时目标行已存在另一条评论并按 `Enter`
- **THEN** 系统拒绝重新挂载并提示，原 outdated 评论保持不变，模式保持

#### Scenario: 取消重新挂载
- **WHEN** 模式中用户按 `Esc` 或 `q`（无预挂载状态）
- **THEN** 退出模式且不写退出提示，评论锚点与 active/outdated 状态不变

#### Scenario: 没有 outdated 评论时进入
- **WHEN** 当前文件没有 outdated 评论时用户按 `m`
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
- **WHEN** 当前文件最后一条 outdated 评论被成功挂载或删除，且没有其他 outdated 评论可处理
- **THEN** 系统退出模式并给出结果提示

#### Scenario: 跳过与循环切换
- **WHEN** 模式中有多条未解决 outdated 评论时用户按 `}`（或 `{`）
- **THEN** 当前评论保持不变，信息卡切换到下一条（或上一条），到达首尾时循环；`s`、`S`、`Tab`、`Shift+Tab` 不再作为跳过键

#### Scenario: 标记为已解决
- **WHEN** 用户在模式中对当前未解决 outdated 评论按 `x`
- **THEN** 该评论 `Resolved` 置为 true 并持久化，仍归属 outdated 类型并保留在模式循环中，信息卡沿用现有已解决样式（绿色 `✓ resolved`）显示，当前评论保持为同一条（不跳转）

#### Scenario: 删除 outdated 评论
- **WHEN** 用户在模式中对当前 outdated 评论按 `d` 并再次按 `d`
- **THEN** 该评论被删除并持久化，随后加载下一条或退出模式；第二次按键不是 `d` 时取消删除并保持当前评论
