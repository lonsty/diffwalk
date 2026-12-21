## MODIFIED Requirements

### Requirement: 评论随比较范围持久化
系统 SHALL 把评论、回复消息与解决记录保存到全局 SQLite 数据库（见 `comment-storage`），按仓库与审阅（MR）身份或非分支对比较的稳定 range key 隔离；以相同 MR 或范围重启后 MUST 恢复评论线程及其稳定 ID；切换base/head ref、切换检出分支或切换 two-dot/three-dot 时 MUST NOT 把其他 MR 或范围的评论显示或导出到当前范围。文件内容之后发生变化时评论 MUST 保留（不自动删除），并在重新加载或打开文件时按内容判定为 active 或 outdated。TUI 的每次评论写操作前 MUST 从数据库重读当前范围，使 CLI/agent 进程写入的回复与解决状态不丢失并在界面可见；外部删除的评论 MUST 在重读后从界面移除，外部新增的评论 MUST 在重读或重载后按当前文件内容判定 active 或 outdated。持久化失败 MUST NOT 崩溃或阻塞界面，评论在当前会话内保持可用。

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

### Requirement: 一键导出评论
系统 SHALL 在 diff 页与文件树页提供导出快捷键，把当前比较范围的 open 评论按文件路径及行号排序生成 Markdown 文本（resolved 与 outdated 评论 MUST NOT 出现在导出内容中）：头部 MUST 简洁包含仓库/服务名、base 标签、head 标签、比较模式与导出评论数；评论 MUST 按文件分组，同一文件只出现一次路径标题，每条评论 MUST 包含稳定评论 ID、行号锚点（有新行号给 `new:<n>`，有旧行号给 `old:<n>`；缺失的一侧省略）、评论所针对的代码行原文与评论正文，不重复说明文件路径与多余措辞。导出 MUST 通过 OSC 52 写入系统剪贴板（在 tmux 中 MUST 使用 tmux 可识别的包装序列），并同时把同一文本保存到 `.git/diffwalk/comments.md`；界面 MUST 给出导出评论数与副本路径的可见提示，并在存在跳过评论时以不重叠的三类型口径报告（`(M resolved, K outdated skipped)`，`resolved` 只计非 outdated 的已解决，`outdated` 计全部 outdated）。当前范围没有 open 评论时 MUST NOT 改写剪贴板或副本，并提示没有可导出的 open 评论及跳过的数量。

#### Scenario: 导出未解决评论
- **WHEN** 当前范围有两个文件的 open 评论，用户在 diff 页或文件树页按导出键
- **THEN** 剪贴板收到按路径与行号排序且标题含评论 ID 的 Markdown 文本，`.git/diffwalk/comments.md` 写入相同内容，界面提示导出数量与文件路径

#### Scenario: 导出内容对 LLM 可读
- **WHEN** 导出某条针对修改后第 42 行的 open 评论 `7k2m6qxa`
- **THEN** 文本包含仓库名、两端标签与比较模式、文件路径、`### [7k2m6qxa] new:42`、该行代码原文以及完整评论正文

#### Scenario: 没有未解决评论
- **WHEN** 当前比较范围没有 open 评论时用户按导出键
- **THEN** 系统提示没有可导出的评论，不发送剪贴板序列也不创建副本文件

#### Scenario: 副本写入失败
- **WHEN** 状态目录不可写但用户触发导出
- **THEN** 系统仍尝试写入剪贴板，并在提示中报告副本保存失败及原因

### Requirement: 评论 active 与 outdated 状态
系统 SHALL 在加载或刷新评论所在文件时，按当前 MR 的基线侧与head 侧内容核对每条评论：评论锚定的文件与行仍可定位、该行当前完整原文与评论保存的原文一致、且评论锚定侧的 blob hash 与创建时记录一致时 MUST 为 active；锚定侧 blob hash 变化、锚定行原文被改写、锚定行被删除、文件不再参与当前比较或head 文件缺失时 MUST 为 outdated。系统 MUST NOT 自动把 outdated 评论重定位到其他行，MUST NOT 通过模糊匹配推断新的位置。outdated 是加载时按当前内容判定的状态，不是已解决；内容恢复一致且锚定侧 blob 与记录一致后重新加载 MUST 恢复 active。outdated 评论 MUST NOT 作为评论卡片渲染在代码行下方。创建与重新挂载评论时 MUST 记录当时锚定侧文件的 blob hash（新侧评论记head 侧，旧侧评论记基线/base侧），重新挂载到新行时 MUST 更新为该行所在锚定侧当前的 blob hash。

#### Scenario: 内容未变化保持 active
- **WHEN** 评论保存后重新加载该文件，锚定行原文一致且锚定侧 blob hash 未变
- **THEN** 评论保持 active 并显示在对应代码行下方

#### Scenario: 锚定行被改写或删除变为 outdated
- **WHEN** 评论保存后head 文件中该行被改写或删除，然后重新加载
- **THEN** 评论变为 outdated，不再显示在代码行下方

#### Scenario: 行偏移后不再静默锚错行
- **WHEN** 评论保存后锚定侧文件在评论行上方插入了行，使原锚定行的文本出现在新的行号上，然后重新加载
- **THEN** 该评论锚定侧 blob hash 已变化、判定为 outdated，不静默保持 active 并指向其他行

#### Scenario: 不做自动重定位
- **WHEN** 被评论行的原文在文件其他行出现，但原锚定行的内容已变化
- **THEN** 评论仍为 outdated，不自动挂到其他行

#### Scenario: 重新挂载后记录新 blob
- **WHEN** 用户把一条 outdated 评论重新挂载到当前文件的另一行
- **THEN** 该评论记录head 行锚定侧当前的 blob hash，随后 reload 保持 active

#### Scenario: 内容恢复后恢复 active
- **WHEN** 已变为 outdated 的评论对应行内容再次与保存的原文一致，且锚定侧 blob hash 恢复为创建时记录的值并重新加载
- **THEN** 评论恢复为 active

### Requirement: 人工重新挂载 outdated 评论
系统 SHALL 在 diff 页提供 `m` 键进入 outdated 评论处理模式，逐条展示当前文件 outdated 评论（按创建顺序，含已解决评论）：底部信息卡 MUST 显示当前评论的 ID、序号 `i/n`、原行标签、原代码引用与完整线程正文；任何定位到可评论行的操作（键盘移动或鼠标单击）MUST 进入预挂载并在head 行下方显示预览卡，`Enter` MUST 把当前评论重挂到预挂载head 行并恢复 active、持久化，head 行已有其他评论时 MUST 拒绝并保持模式；`}` MUST 跳过并切下一条、`{` 切上一条，`x` MUST 在当前条上切换 resolved 状态并**留在当前条**（不跳转、不退出模式），`d` MUST 经二次确认后删除当前评论；只有 `Enter` 挂载与 `d` 删除使当前评论离开 outdated 列表，成功后 MUST 自动加载下一条剩余 outdated 评论，没有剩余时退出模式；`Esc`/`q` MUST 取消预挂载或退出模式；模式期间 `Enter` MUST NOT 打开评论编辑器，其他页面快捷键 MUST NOT 触发普通操作；当前文件没有 outdated 评论时按 `m` MUST 提示且不进入模式。重新挂载 MUST 更新锚点与 blob hash 但保留线程的全部消息与 ID；在模式中解决/重新打开 MUST 记录当前操作者。外部重读使当前评论已不存在或不再属于 outdated 列表时，模式 MUST 自动切到下一条剩余 outdated 评论（优先未解决），没有剩余时退出模式。

#### Scenario: 重新挂载到新的代码行
- **WHEN** 当前文件有一条未解决 outdated 评论，用户按 `m` 后把光标移到新的可评论行并按 `Enter`
- **THEN** 该评论锚定到head 行并恢复 active，操作提示显示重新挂载后的行，评论卡片显示在head 行下方且保留原有消息

#### Scenario: 目标行已有评论
- **WHEN** 重新挂载时head 行已存在另一条评论并按 `Enter`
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

### Requirement: outdated 评论处理模式鼠标与预挂载
outdated 评论处理模式（`m`，见前置 change）中系统 SHALL 启用鼠标：滚轮 MUST 只滚动 diff 视图且不移动光标、不改变预挂载；单击可评论行 MUST 移动光标并进入预挂载，预挂载状态下移动光标或单击其他可评论行 MUST 让预挂载跟随；单击不可评论或已有其他评论的行 MUST 提示拒绝且不改变预挂载；双击可评论行 MUST 直接完成当前评论的重新挂载，不保留预挂载确认阶段。存在预挂载时按 `Enter` MUST 挂载预挂载head 行、按 `Esc` MUST 只取消预挂载并回到信息卡状态；没有预挂载时 `Esc` MUST 退出模式。模式内鼠标 MUST NOT 触发 ref chip 切换、quick 按钮、编辑器或折叠。

#### Scenario: 单击进入预挂载
- **WHEN** 模式中用户单击一个可评论行
- **THEN** 光标移到该行并进入预挂载，该行下方显示虚线预览卡，底部信息卡隐藏

#### Scenario: 滚轮滚动不改变状态
- **WHEN** 模式中用户滚动鼠标滚轮
- **THEN** diff 视图滚动，光标行、预挂载目标与当前评论均保持不变

#### Scenario: 预挂载跟随光标
- **WHEN** 预挂载状态下用户用 `j`/`k` 移动光标到另一个可评论行
- **THEN** 预挂载预览卡移动到新的光标行下方，底部信息卡保持隐藏

#### Scenario: 双击一步挂载
- **WHEN** 模式中用户双击一个可评论行
- **THEN** 当前评论直接挂载到该行并恢复 active，不经过预挂载确认，随后加载下一条或退出模式

#### Scenario: Esc 先取消预挂载
- **WHEN** 预挂载状态下用户按 `Esc`
- **THEN** 预挂载取消，底部信息卡重新显示当前评论，仍停留在模式中

#### Scenario: 单击不可评论或已有评论的行
- **WHEN** 模式中用户单击非代码行或已有其他评论的行
- **THEN** 系统提示拒绝并保持当前光标、预挂载与评论不变

#### Scenario: 模式内鼠标不触发普通操作
- **WHEN** 模式打开时用户点击 ref chip 或 quick 按钮等非 diff 区域
- **THEN** 不切换比较范围、不触发页面快捷动作、不打开编辑器或折叠评论

### Requirement: 审阅（MR）身份
系统 SHALL 为分支对比较建立审阅（MR）身份：当base是分支引用且head 是 working tree（检出分支）或分支引用时，评论与审阅标记按 `(比较模式, base 分支名, head 分支名)` 归为同一个 MR；同一分支对无论通过 working tree 还是该分支 tip 选择，MUST 落到同一个 MR 并共享评论与审阅标记。head 为 detached HEAD 的 working tree、base 为固定历史提交、以及比较两个固定提交时 MUST 使用按解析后 commit 计算的稳定 range key，MUST NOT 与任何 MR 共享评论。two-dot 与 three-dot 模式 MUST 各自拥有独立的 MR 评论集。切换检出的 feature 分支或改变分支对 MUST NOT 显示或导出其他 MR 的评论。

#### Scenario: 同一分支对的多入口归为同一 MR
- **WHEN** 用户先以base `origin/master`、head working tree（检出 `feature/x`）添加评论，随后改为选择 `origin/master` 与 `feature/x` 分支 tip，再重启重新打开 working tree 目标
- **THEN** 三个入口加载到同一个 MR 的同一组评论与审阅标记

#### Scenario: 切换 feature 分支隔离评论
- **WHEN** 用户在 `feature/x` 的 working tree 上添加评论后检出 `feature/y`
- **THEN** 当前 MR 不显示也不导出 `feature/x` 的评论，切回 `feature/x` 时原评论恢复

#### Scenario: 比较模式仍隔离
- **WHEN** 用户在三 dot 模式添加评论后切换到 two-dot 模式
- **THEN** 当前 MR 不显示也不导出 three-dot 的评论，切回 three-dot 时原评论恢复

#### Scenario: 非分支对比较不共享评论
- **WHEN** 用户把base固定到历史 commit，或head 是 detached HEAD 的 working tree
- **THEN** 评论按解析后的 commit 对存储，不与同名的分支 MR 混用

### Requirement: MR 基线追踪与前进提示
系统 SHALL 为每个 MR 记录上次加载时生效的比较基线 commit：two-dot 为base 解析的 commit，three-dot 为base 与 head的 merge-base。重新加载时若基线 commit 发生变化（例如 fetch 或base 分支前进），MUST 在状态栏给出可见提示，包含旧、新基线短 hash 与被重新校验的评论数量，且 MUST NOT 静默更新记录而不提示。基线未变时 MUST NOT 给出该提示。基线变化时仅锚定侧 blob 发生变化的评论 MUST 被标记为 outdated，锚定侧 blob 未变且引用文本一致的评论 MUST 保持 active。

#### Scenario: 基线前进给出提示
- **WHEN** MR 已记录基线 commit `a1b2c3`，fetch 后base 分支前进到 `d4e5f6`，用户重新加载
- **THEN** 状态栏提示基线已前进（含旧、新短 hash 与重新校验的评论数量），MR 记录更新为新基线，未被base变化影响的评论保持 active

#### Scenario: 基线未变不提示
- **WHEN** 用户按重新加载且基线 commit 未变化
- **THEN** 不出现基线前进提示
