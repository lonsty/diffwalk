# Spec Delta

## MODIFIED Requirements

### Requirement: 评论随比较范围持久化
系统 SHALL 把评论、回复消息与解决记录保存到全局 SQLite 数据库（见 `comment-storage`），按仓库与审阅（MR）身份或非分支对比较的稳定 range key 隔离；以相同 MR 或范围重启后 MUST 恢复评论线程及其稳定 ID；切换源/目标 ref、切换检出分支或切换 two-dot/three-dot 时 MUST NOT 把其他 MR 或范围的评论显示或导出到当前范围。文件内容之后发生变化时评论 MUST 保留（不自动删除），并在重新加载或打开文件时按内容判定为 active 或 outdated。TUI 的每次评论写操作前 MUST 从数据库重读当前范围，使 CLI/agent 进程写入的回复与解决状态不丢失并在界面可见；外部删除的评论 MUST 在重读后从界面移除，外部新增的评论 MUST 在重读或重载后按当前文件内容判定 active 或 outdated。持久化失败 MUST NOT 崩溃或阻塞界面，评论在当前会话内保持可用。

#### Scenario: 重启恢复评论
- **WHEN** 用户添加评论与回复后退出，并以相同分支对与比较模式重启
- **THEN** 该评论线程、消息与 ID 恢复，并按当前文件内容判定为 active 或 outdated

#### Scenario: 比较模式隔离
- **WHEN** 用户在 two-dot 模式添加评论后切换到 three-dot 模式
- **THEN** 当前 MR 不显示也不导出 two-dot 的评论，切回 two-dot 时原评论恢复

#### Scenario: 写入失败仍可用
- **WHEN** 数据库所在目录不可写
- **THEN** 用户仍可在当前会话添加、查看与导出评论，界面不崩溃

#### Scenario: 外部回复在 TUI 中可见
- **WHEN** agent 通过 CLI 回复当前范围的一条评论后用户刷新或进行下一次评论写操作
- **THEN** TUI 重读数据库后显示该回复及作者，CLI 的并发修改不被覆盖

#### Scenario: 外部删除后不再显示
- **WHEN** agent 通过 CLI 删除当前范围的一条评论，用户在 TUI 按 `r` 或继续操作
- **THEN** 重读后该评论不再显示在其原锚点或评论计数中

#### Scenario: 外部新增评论在重载后判定状态
- **WHEN** agent 通过 CLI 新增一条锚定在已变化行的评论，用户在 TUI 刷新当前文件
- **THEN** 重读并重新判定后该评论以 active 或 outdated 的对应状态显示

### Requirement: 人工重新挂载 outdated 评论
系统 SHALL 在 diff 页提供 `m` 键进入 outdated 评论处理模式，逐条展示当前文件 outdated 评论（按创建顺序，含已解决评论）：底部信息卡 MUST 显示当前评论的 ID、序号 `i/n`、原行标签、原代码引用与完整线程正文；任何定位到可评论行的操作（键盘移动或鼠标单击）MUST 进入预挂载并在目标行下方显示预览卡，`Enter` MUST 把当前评论重挂到预挂载目标行并恢复 active、持久化，目标行已有其他评论时 MUST 拒绝并保持模式；`}` MUST 跳过并切下一条、`{` 切上一条，`x` MUST 在当前条上切换 resolved 状态并**留在当前条**（不跳转、不退出模式），`d` MUST 经二次确认后删除当前评论；只有 `Enter` 挂载与 `d` 删除使当前评论离开 outdated 列表，成功后 MUST 自动加载下一条剩余 outdated 评论，没有剩余时退出模式；`Esc`/`q` MUST 取消预挂载或退出模式；模式期间 `Enter` MUST NOT 打开评论编辑器，其他页面快捷键 MUST NOT 触发普通操作；当前文件没有 outdated 评论时按 `m` MUST 提示且不进入模式。重新挂载 MUST 更新锚点与 blob hash 但保留线程的全部消息与 ID；在模式中解决/重新打开 MUST 记录当前操作者。外部重读使当前评论已不存在或不再属于 outdated 列表时，模式 MUST 自动切到下一条剩余 outdated 评论（优先未解决），没有剩余时退出模式。

#### Scenario: 重新挂载到新的代码行
- **WHEN** 当前文件有一条未解决 outdated 评论，用户按 `m` 后把光标移到新的可评论行并按 `Enter`
- **THEN** 该评论锚定到目标行并恢复 active，操作提示显示重新挂载后的行，评论卡片显示在目标行下方且保留原有消息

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
- **THEN** diff 视图底部显示当前评论信息卡，包含评论 ID、序号、原行标签、原代码引用行与完整评论线程正文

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
- **THEN** 该评论 `Resolved` 置为 true 并记录当前 git 用户与来源 `human`，仍归属 outdated 类型并保留在模式循环中，信息卡沿用现有已解决样式（绿色 `✓ resolved`）显示，当前评论保持为同一条（不跳转）

#### Scenario: 删除 outdated 评论
- **WHEN** 用户在模式中对当前 outdated 评论按 `d` 并再次按 `d`
- **THEN** 该评论被删除并持久化，随后加载下一条或退出模式；第二次按键不是 `d` 时取消删除并保持当前评论

#### Scenario: 当前评论被外部删除后自动前进
- **WHEN** 模式打开时当前评论被 CLI 删除，用户触发重读或下一次模式操作
- **THEN** 模式自动选中下一条剩余 outdated 评论，没有剩余时退出模式，不停留在已不存在的 ID
