# Spec Delta

## MODIFIED Requirements

### Requirement: 评论稳定 ID 与完整行原文
系统 SHALL 为每条评论分配在全局数据库中唯一且稳定的评论 ID（`c` 前缀加 8 位小写 base32 随机串，如 `c7k2m6qxa`），评论编辑、回复、解决/重新打开、重新挂载或重新加载后 MUST 保持不变；评论 MUST 保存评论时目标代码行的完整原文（不包含行号前缀、ANSI 与 diff 标记，不因终端宽度或并排折行被截断）。重新加载与导出、发送 MUST 使用该完整原文判断评论状态并展示引用。评论 ID MUST 在写入数据库后持续可用，供 `diffwalk comment` CLI 引用评论。

#### Scenario: 创建评论分配 ID 与完整原文
- **WHEN** 用户在 diff 代码行创建评论
- **THEN** 评论获得一个形如 `c7k2m6qxa` 的唯一 ID，并保存该代码行的完整原文；终端宽度不足以完整显示该行时保存的原文仍为完整一行

#### Scenario: 重新挂载后 ID 不变
- **WHEN** 用户把一条 outdated 评论重新挂载到新的代码行
- **THEN** 该评论沿用原 ID，不再获得新 ID

### Requirement: 评论随比较范围持久化
系统 SHALL 把评论、回复消息与解决记录保存到全局 SQLite 数据库（见 `comment-storage`），按仓库与审阅（MR）身份或非分支对比较的稳定 range key 隔离；以相同 MR 或范围重启后 MUST 恢复评论线程及其稳定 ID；切换源/目标 ref、切换检出分支或切换 two-dot/three-dot 时 MUST NOT 把其他 MR 或范围的评论显示或导出到当前范围。文件内容之后发生变化时评论 MUST 保留（不自动删除），并在重新加载或打开文件时按内容判定为 active 或 outdated。TUI 的每次评论写操作前 MUST 从数据库重读当前范围，使 CLI/agent 进程写入的回复与解决状态不丢失并在界面可见。持久化失败 MUST NOT 崩溃或阻塞界面，评论在当前会话内保持可用。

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

### Requirement: 行内评论展示与折叠
系统 SHALL 在已评论代码行的紧下方以 GitHub 风格的评论卡片显示评论线程（完整圆角边框与左右边框、带行号标签与作者的标题、根评论正文与各条回复正文及作者、换行正文与填满框内区域的评论背景），卡片与编辑器 MUST 与 diff 左边缘对齐并占满终端宽度（与页面分隔线右端对齐），并使用按主题区分的评论配色（见评论配色要求）。同一条代码行折成多个显示行（并排布局折行续行）时，其评论卡片 MUST 只在该行组之后出现一次，MUST NOT 在每个折行续行下重复渲染；折叠高亮 MUST 覆盖该行组全部显示行。折叠后的评论 MUST NOT 额外占用显示行，改为以高亮背景标示其所在代码行存在评论，已解决评论 MUST 默认折叠；`z` MUST 折叠/展开当前文件全部评论，双击带评论的代码行或评论卡片 MUST 只切换该条评论折叠状态，双击无评论代码行 MUST 打开该行编辑器，`i` MUST 可编辑已有评论的根评论（或新建评论），回复键 MUST 打开回复编辑器向已有评论追加回复。编辑器与评论框的键位提示 MUST 只显示在页脚，不在框内重复。

#### Scenario: 评论行显示
- **WHEN** 某代码行保存了多行评论
- **THEN** 该行下方显示评论卡片，页脚评论数加一

#### Scenario: 线程卡片展示回复
- **WHEN** 某评论有一条根消息与两条回复（作者分别为 `Claude` 与 `eilianxiao`）
- **THEN** 卡片按序号显示全部消息与各自作者，回复不替换也不隐藏根消息

#### Scenario: 折行代码行的评论只显示一次
- **WHEN** 在并排布局中为一条折成多个显示行的代码行添加评论
- **THEN** 评论卡片只在该行组最后一个显示行下方出现一次，行组中间的续行下方不出现评论卡片

#### Scenario: 折叠与展开评论
- **WHEN** 用户按 `z`，或双击带评论的代码行/评论卡片
- **THEN** `z` 折叠或展开当前文件全部评论；折叠后不显示评论卡片行，仅该代码行以高亮背景标示；双击单行只切换该条评论的折叠状态；双击无评论行打开编辑器

### Requirement: 评论已解决
系统 MUST 支持在 diff 页把光标所在 active 评论标记为已解决/重新打开（`x`）；已解决评论 MUST 默认折叠并以已解决样式显示（展开时显示解决人与 `✓ resolved · new 42`）且保持持久化，重新打开 MUST 恢复未解决状态并清空解决人字段，编辑或回复评论 MUST 保留其已解决状态；由 TUI 执行解决/重新打开时解决人 MUST 记录为当前 git 用户与来源 `human`。outdated 评论不渲染为卡片，由重新挂载流程管理。`d` 删除当前行评论 MUST 需二次确认：首次按 `d` 不删除评论，状态栏显示确认提示（`delete comment? d confirm · any other key cancel`），再次按 `d` 才删除并持久化；按其他任意键 MUST 取消并提示 `delete cancelled`，取消键被消费、不再触发普通键位。diff 页页脚 MUST 显示**当前文件**的三类型评论计数（`N comments (X open, Y resolved, Z outdated)`，为零的类型省略；当前文件无评论时不显示计数），MUST NOT 显示当前范围的总数；保存、标记、回复、重新挂载或删除评论后 MUST 立即刷新行内展示与计数，且不因结果立即可见而额外写成功提示。

#### Scenario: 标记已解决并重新打开
- **WHEN** 用户把 diff 行光标移到有 active 评论的行并按 `x`
- **THEN** 评论默认折叠并以已解决样式标示，页脚当前文件计数按三类型更新；再次按 `x` 恢复未解决状态

#### Scenario: 解决人记录
- **WHEN** git 配置 `user.name` 为 `eilianxiao`，用户在 diff 页按 `x` 解决评论，或通过 CLI 以 `--as Claude` 解决评论
- **THEN** 该评论记录的解决人分别为 `eilianxiao`（来源 `human`）与 `Claude`（来源 `claude`），卡片已解决标题显示该解决人；重新打开清空解决人

#### Scenario: 删除评论
- **WHEN** 用户把光标移到有 active 评论的行并连续按两次 `d`
- **THEN** 第一次按 `d` 仅显示确认提示且评论仍在；第二次按 `d` 后该评论线程（含回复）被删除并持久化，页脚当前文件评论数减一

#### Scenario: 取消删除
- **WHEN** 用户按 `d` 进入确认态后按其他任意键（如 `j` 或 `Esc`）
- **THEN** 评论保持不变，状态栏提示取消，取消键被消费（不触发该键的普通动作）

#### Scenario: 无评论时删除
- **WHEN** 光标所在行没有 active 评论时用户按 `d`
- **THEN** 不进入确认态，状态栏提示该行没有评论

### Requirement: 导出与发送只包含 active 评论
系统 SHALL 让评论导出与发送只包含当前比较范围内类型为 open 的评论，resolved 与 outdated 评论 MUST NOT 出现在导出内容、剪贴板、副本或发送文本中；导出与发送提示 MUST 按三类型不重叠地说明被跳过的 resolved 与 outdated 评论数量（`resolved` 只计非 outdated 的已解决，`outdated` 计全部 outdated）。导出文本中每条评论的标题 MUST 包含稳定评论 ID（格式 `### [<id>] <行锚点>`），正文 MUST 包含线程全部消息与作者，并 MUST 附带 `diffwalk comment reply/resolve` CLI 提示，供 agent 回复、解决或保持打开；当前范围没有 open 评论时 MUST NOT 改写剪贴板、副本或发送消息，并提示没有可导出/发送的 open 评论且说明跳过的数量。

#### Scenario: 跳过 outdated 评论导出
- **WHEN** 当前范围有 1 条 open 评论与 1 条 outdated 评论，用户按导出或发送键
- **THEN** 导出与发送文本只包含 open 评论，提示报告跳过了 1 条 outdated 评论

#### Scenario: 导出标题包含评论 ID
- **WHEN** 导出一条 ID 为 `c7k2m6qxa` 的 open 评论
- **THEN** 其标题形如 `### [c7k2m6qxa] new:42`，包含 ID 与行锚点

#### Scenario: 导出包含回复与 CLI 提示
- **WHEN** 导出一条已有 Claude 回复的 open 评论
- **THEN** 导出文本按消息顺序显示根评论与回复的作者与正文，并在头部提示 `diffwalk comment reply <id> --as <name> --message ...` 与 `diffwalk comment resolve <id> --as <name>`

#### Scenario: 只有 outdated 评论时导出或发送
- **WHEN** 当前范围只有 outdated 评论，用户按导出或发送键
- **THEN** 系统不写剪贴板、副本也不连接会话，提示没有可导出/发送的 open 评论并给出 outdated 数量

### Requirement: 人工重新挂载 outdated 评论
系统 SHALL 在 diff 页提供 `m` 键进入 outdated 评论处理模式，逐条展示当前文件 outdated 评论（按创建顺序，含已解决评论）：底部信息卡 MUST 显示当前评论的 ID、序号 `i/n`、原行标签、原代码引用与完整线程正文；任何定位到可评论行的操作（键盘移动或鼠标单击）MUST 进入预挂载并在目标行下方显示预览卡，`Enter` MUST 把当前评论重挂到预挂载目标行并恢复 active、持久化，目标行已有其他评论时 MUST 拒绝并保持模式；`}` MUST 跳过并切下一条、`{` 切上一条，`x` MUST 在当前条上切换 resolved 状态并**留在当前条**（不跳转、不退出模式），`d` MUST 经二次确认后删除当前评论；只有 `Enter` 挂载与 `d` 删除使当前评论离开 outdated 列表，成功后 MUST 自动加载下一条剩余 outdated 评论，没有剩余时退出模式；`Esc`/`q` MUST 取消预挂载或退出模式；模式期间 `Enter` MUST NOT 打开评论编辑器，其他页面快捷键 MUST NOT 触发普通操作；当前文件没有 outdated 评论时按 `m` MUST 提示且不进入模式。重新挂载 MUST 更新锚点与 blob hash 但保留线程的全部消息与 ID；在模式中解决/重新打开 MUST 记录当前操作者。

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

### Requirement: 已解决 outdated 评论留在模式循环中
outdated 评论处理模式的循环列表 MUST 包含当前文件所有 outdated 评论（已解决与未解决，按创建顺序）；进入模式时 MUST 优先选中第一条未解决 outdated 评论（若全部已解决则选中第一条已解决）；已解决评论的信息卡 MUST 沿用现有已解决样式（绿色 `✓ resolved` 标记 + 暗色行号标签，卡片配色与其他评论一致，不新增特殊只读配色），表示已处理；在已解决评论上 `x` MUST 重新打开为未解决 outdated 并保持当前条（持久化，清空解决人，恢复可挂载），`d` MUST 删除，`s`/`S` MUST 正常跳过切换；outdated 计数（树页 `!N`、diff 页 `K outdated`）MUST 统计全部 outdated 评论（含已解决 outdated），与模式循环总数一致；导出/发送 MUST 继续跳过所有 outdated 评论。

#### Scenario: 已解决评论保留在循环
- **WHEN** 模式中有 1 条未解决和 1 条已解决 outdated 评论，用户按 `s`
- **THEN** 循环在两条之间切换，已解决评论的信息卡沿用绿色 `✓ resolved` 已解决样式显示（与 active 已解决评论一致）

#### Scenario: 重新打开已解决 outdated
- **WHEN** 当前评论已解决 outdated，用户按 `x`
- **THEN** 该评论恢复未解决状态并持久化，解决人清空，类型仍为 outdated，计数不变，样式恢复常规（可挂载），当前条不变

#### Scenario: 进入模式优先未解决
- **WHEN** 当前文件同时存在已解决与未解决 outdated 评论，用户按 `m`
- **THEN** 模式首先选中创建最早（按序号最小）的未解决 outdated 评论

#### Scenario: 只有已解决评论时进入模式
- **WHEN** 当前文件只有已解决 outdated 评论，用户按 `m`
- **THEN** 仍进入模式并选中第一条已解决评论（沿用已解决样式，绿色 `✓ resolved`），允许重新打开或删除

### Requirement: 评论编辑器按键说明
系统 SHALL 在帮助页与 `--help` 中准确说明评论与回复编辑器按键：`Enter` 保存，`Shift+Enter` 换行，`Ctrl+J` 为终端无法上报 `Shift+Enter` 时的换行回退，`Ctrl+S` 与 `Enter` 等价；新建/编辑评论编辑器的内容保存根消息（空内容删除评论），回复编辑器保存后追加消息而不替换根消息、空回复 MUST 不追加并关闭编辑器。

#### Scenario: 键位说明准确
- **WHEN** 查看帮助页或 `--help`
- **THEN** 列出回复键与编辑器键位，回复编辑器空内容不追加消息的说明与实际行为一致
