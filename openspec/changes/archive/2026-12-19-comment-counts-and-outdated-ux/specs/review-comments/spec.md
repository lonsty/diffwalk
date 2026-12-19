# Spec Delta

## ADDED Requirements

### Requirement: 评论三类型计数规则
评论计数 MUST 统一为三种互斥类型并满足恒等式 `total = open + resolved + outdated`：`open` 为既非 outdated 也未 resolved 的评论；`resolved` 为非 outdated 且已 resolved 的评论；`outdated` 为所有 outdated 评论（无论是否 resolved）。所有界面、导出/发送跳过统计与 outdated 模式循环 MUST 只使用这一套口径，MUST NOT 出现 `unresolved` 等与 `open` 重叠的计数词；`!N`、`K outdated` 与模式循环总数 MUST 均等于对应范围或文件的 `outdated` 总数。已解决 outdated 评论归入 `outdated` 类型，不重复计入 `resolved`。

#### Scenario: 三类型恒等
- **WHEN** 范围包含 4 条 open、1 条 active 已解决、3 条 outdated（其中 1 条已解决）
- **THEN** 各处计数统一显示 `8 comments (4 open, 1 resolved, 3 outdated)`，8 = 4 + 1 + 3；`!N`/`K outdated` 与 outdated 模式循环总数均为 3

#### Scenario: 未解决词不再出现
- **WHEN** 任一页面显示评论计数或导出/发送提示
- **THEN** 使用 `open`、`resolved`、`outdated` 三种类型词，不出现 `unresolved` 或 `active` 计数词

## MODIFIED Requirements

### Requirement: 评论已解决
系统 MUST 支持在 diff 页把光标所在 active 评论标记为已解决/重新打开（`x`）；已解决评论 MUST 默认折叠并以已解决样式显示（展开时为 `✓ resolved · new 42`）且保持持久化，重新打开 MUST 恢复未解决状态，编辑评论 MUST 保留其已解决状态；outdated 评论不渲染为卡片，由重新挂载流程管理。`d` 删除当前行评论 MUST 需二次确认：首次按 `d` 不删除评论，状态栏显示确认提示（`delete comment? d confirm · any other key cancel`），再次按 `d` 才删除并持久化；按其他任意键 MUST 取消并提示 `delete cancelled`，取消键被消费、不再触发普通键位。diff 页页脚 MUST 显示**当前文件**的三类型评论计数（`N comments (X open, Y resolved, Z outdated)`，为零的类型省略；当前文件无评论时不显示计数），MUST NOT 显示当前范围的总数；保存、标记、重新挂载或删除评论后 MUST 立即刷新行内展示与计数，且不因结果立即可见而额外写成功提示。

#### Scenario: 标记已解决并重新打开
- **WHEN** 用户把 diff 行光标移到有 active 评论的行并按 `x`
- **THEN** 评论默认折叠并以已解决样式标示，页脚当前文件计数按三类型更新；再次按 `x` 恢复未解决状态

#### Scenario: 删除评论
- **WHEN** 用户把光标移到有 active 评论的行并连续按两次 `d`
- **THEN** 第一次按 `d` 仅显示确认提示且评论仍在；第二次按 `d` 后该行评论被删除并持久化，页脚当前文件评论数减一

#### Scenario: 取消删除
- **WHEN** 用户按 `d` 进入确认态后按其他任意键（如 `j` 或 `Esc`）
- **THEN** 评论保持不变，状态栏提示取消，取消键被消费（不触发该键的普通动作）

#### Scenario: 无评论时删除
- **WHEN** 光标所在行没有 active 评论时用户按 `d`
- **THEN** 不进入确认态，状态栏提示该行没有评论

### Requirement: 发送评论到运行中的 Claude 会话
系统 SHALL 在 diff 页与文件树页提供发送快捷键（`Y`），把与导出一致的 Markdown 评论文本（仅 open 评论）发送给用户选中的本机运行中 Claude Code 会话；发送 MUST 复用导出格式并把副本保存到 `.git/diffwalk/comments.md`。范围没有 open 评论时 MUST NOT 打开选择器或发送。运行中会话的发现、选择器与本地套接字投递协议见 `claude-session-send` 能力。

#### Scenario: 发送到指定会话
- **WHEN** 当前范围存在 open 评论，用户按 `Y` 在会话选择器中选择一个运行中的会话并确认
- **THEN** 该会话收到包含评论 ID 的完整导出 Markdown 文本，`.git/diffwalk/comments.md` 保存相同内容，界面提示发送结果

#### Scenario: 没有未解决评论时发送
- **WHEN** 当前比较范围没有 open 评论（只有 resolved 或 outdated 评论）时用户按 `Y`
- **THEN** 系统提示没有可发送的评论，不打开选择器也不连接会话

### Requirement: 一键导出评论
系统 SHALL 在 diff 页与文件树页提供导出快捷键，把当前比较范围的 open 评论按文件路径及行号排序生成 Markdown 文本（resolved 与 outdated 评论 MUST NOT 出现在导出内容中）：头部 MUST 简洁包含仓库/服务名、源端标签、目标端标签、比较模式与导出评论数；评论 MUST 按文件分组，同一文件只出现一次路径标题，每条评论 MUST 包含稳定评论 ID、行号锚点（有新行号给 `new:<n>`，有旧行号给 `old:<n>`；缺失的一侧省略）、评论所针对的代码行原文与评论正文，不重复说明文件路径与多余措辞。导出 MUST 通过 OSC 52 写入系统剪贴板（在 tmux 中 MUST 使用 tmux 可识别的包装序列），并同时把同一文本保存到 `.git/diffwalk/comments.md`；界面 MUST 给出导出评论数与副本路径的可见提示，并在存在跳过评论时以不重叠的三类型口径报告（`(M resolved, K outdated skipped)`，`resolved` 只计非 outdated 的已解决，`outdated` 计全部 outdated）。当前范围没有 open 评论时 MUST NOT 改写剪贴板或副本，并提示没有可导出的 open 评论及跳过的数量。

#### Scenario: 导出未解决评论
- **WHEN** 当前范围有两个文件的 open 评论，用户在 diff 页或文件树页按导出键
- **THEN** 剪贴板收到按路径与行号排序且标题含评论 ID 的 Markdown 文本，`.git/diffwalk/comments.md` 写入相同内容，界面提示导出数量与文件路径

#### Scenario: 导出内容对 LLM 可读
- **WHEN** 导出某条针对修改后第 42 行的 open 评论 `c1`
- **THEN** 文本包含仓库名、两端标签与比较模式、文件路径、`### [c1] new:42`、该行代码原文以及完整评论正文

#### Scenario: 没有未解决评论
- **WHEN** 当前比较范围没有 open 评论时用户按导出键
- **THEN** 系统提示没有可导出的评论，不发送剪贴板序列也不创建副本文件

#### Scenario: 副本写入失败
- **WHEN** 状态目录不可写但用户触发导出
- **THEN** 系统仍尝试写入剪贴板，并在提示中报告副本保存失败及原因

### Requirement: outdated 评论的发现与计数
系统 SHALL 让用户发现 outdated 评论：文件树页对存在 outdated 评论的文件在状态区以警告样式显示 `!N`（N 为该文件 outdated 评论总数，含已解决 outdated），diff 页页脚对当前文件存在 outdated 评论时显示 `K outdated`（K 为该文件 outdated 评论总数，含已解决 outdated），重新加载后产生新的 outdated 评论时 MUST 在状态栏给出可见且包含数量的提示。树页与 diff 页的评论计数 MUST 采用三类型口径（见评论三类型计数规则），且 `!N`/`K outdated` 与模式循环总数一致。保存、重新挂载、标记已解决或删除评论后 MUST 立即刷新上述计数与提示。

#### Scenario: 树页显示 outdated 警告
- **WHEN** 某文件有 1 条 open 评论与 1 条 outdated 评论
- **THEN** 该文件状态区在评论计数外显示 `!1` 警告标记

#### Scenario: diff 页页脚显示 outdated 数量
- **WHEN** 当前文件存在 2 条 outdated 评论（含已解决 outdated），用户打开该文件的 diff 页
- **THEN** diff 页页脚显示 `2 comments (2 outdated)` 且与模式循环总数一致

#### Scenario: 重新加载产生新 outdated 提示
- **WHEN** 用户刷新后有一条原本 active 的评论变为 outdated
- **THEN** 状态栏显示包含新变为 outdated 评论数量的提示

### Requirement: 人工重新挂载 outdated 评论
系统 SHALL 在 diff 页提供 `m` 键进入 outdated 评论处理模式，逐条展示当前文件 outdated 评论（ID 数字顺序，含已解决评论）：底部信息卡 MUST 显示当前评论的 ID、序号 `i/n`、原行标签、原代码引用与正文；任何定位到可评论行的操作（键盘移动或鼠标单击）MUST 进入预挂载并在目标行下方显示预览卡，`Enter` MUST 把当前评论重挂到预挂载目标行并恢复 active、持久化，目标行已有其他评论时 MUST 拒绝并保持模式；`s`/`Tab` MUST 跳过并切下一条、`S`/`Shift+Tab` 切上一条，`x` MUST 在当前条上切换 resolved 状态并**留在当前条**（不跳转、不退出模式），`d` MUST 经二次确认后删除当前评论；只有 `Enter` 挂载与 `d` 删除使当前评论离开 outdated 列表，成功后 MUST 自动加载下一条剩余 outdated 评论，没有剩余时退出模式；`Esc` MUST 取消预挂载或退出模式；模式期间 `Enter` MUST NOT 打开评论编辑器，其他页面快捷键 MUST NOT 触发普通操作；当前文件没有 outdated 评论时按 `m` MUST 提示且不进入模式。

#### Scenario: 重新挂载到新的代码行
- **WHEN** 当前文件有一条未解决 outdated 评论，用户按 `m` 后把光标移到新的可评论行并按 `Enter`
- **THEN** 该评论锚定到目标行并恢复 active，操作提示显示重新挂载后的行，评论卡片显示在目标行下方

#### Scenario: 目标行已有评论
- **WHEN** 重新挂载时目标行已存在另一条评论并按 `Enter`
- **THEN** 系统拒绝重新挂载并提示，原 outdated 评论保持不变，模式保持

#### Scenario: 取消重新挂载
- **WHEN** 模式中用户按 `Esc`（无预挂载状态）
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
- **WHEN** 模式中有多条未解决 outdated 评论时用户按 `s`/`Tab`（或 `S`/`Shift+Tab`）
- **THEN** 当前评论保持不变，信息卡切换到下一条（或上一条），到达首尾时循环

#### Scenario: 标记为已解决
- **WHEN** 用户在模式中对当前未解决 outdated 评论按 `x`
- **THEN** 该评论 `Resolved` 置为 true 并持久化，仍归属 outdated 类型并保留在模式循环中，信息卡沿用现有已解决样式（绿色 `✓ resolved`）显示，当前评论保持为同一条（不跳转）

#### Scenario: 删除 outdated 评论
- **WHEN** 用户在模式中对当前 outdated 评论按 `d` 并再次按 `d`
- **THEN** 该评论被删除并持久化，随后加载下一条或退出模式；第二次按键不是 `d` 时取消删除并保持当前评论

### Requirement: 导出与发送只包含 active 评论
系统 SHALL 让评论导出与发送只包含当前比较范围内类型为 open 的评论，resolved 与 outdated 评论 MUST NOT 出现在导出内容、剪贴板、副本或发送文本中；导出与发送提示 MUST 按三类型不重叠地说明被跳过的 resolved 与 outdated 评论数量（`resolved` 只计非 outdated 的已解决，`outdated` 计全部 outdated）。导出文本中每条评论的标题 MUST 包含稳定评论 ID（格式 `### [<id>] <行锚点>`），为后续 CLI 更新评论状态和回复保留引用；当前范围没有 open 评论时 MUST NOT 改写剪贴板、副本或发送消息，并提示没有可导出/发送的 open 评论且说明跳过的数量。

#### Scenario: 跳过 outdated 评论导出
- **WHEN** 当前范围有 1 条 open 评论与 1 条 outdated 评论，用户按导出或发送键
- **THEN** 导出与发送文本只包含 open 评论，提示报告跳过了 1 条 outdated 评论

#### Scenario: 导出标题包含评论 ID
- **WHEN** 导出一条 ID 为 `c1` 的 open 评论
- **THEN** 其标题形如 `### [c1] new:42`，包含 ID 与行锚点

#### Scenario: 只有 outdated 评论时导出或发送
- **WHEN** 当前范围只有 outdated 评论，用户按导出或发送键
- **THEN** 系统不写剪贴板、副本也不连接会话，提示没有可导出/发送的 open 评论并给出 outdated 数量

### Requirement: 已解决 outdated 评论留在模式循环中
outdated 评论处理模式的循环列表 MUST 包含当前文件所有 outdated 评论（已解决与未解决，按 ID 数字顺序）；进入模式时 MUST 优先选中第一条未解决 outdated 评论（若全部已解决则选中第一条已解决）；已解决评论的信息卡 MUST 沿用现有已解决样式（绿色 `✓ resolved` 标记 + 暗色行号标签，卡片配色与其他评论一致，不新增特殊只读配色），表示已处理；在已解决评论上 `x` MUST 重新打开为未解决 outdated 并保持当前条（持久化，恢复可挂载），`d` MUST 删除，`s`/`S` MUST 正常跳过切换；outdated 计数（树页 `!N`、diff 页 `K outdated`）MUST 统计全部 outdated 评论（含已解决 outdated），与模式循环总数一致；导出/发送 MUST 继续跳过所有 outdated 评论。

#### Scenario: 已解决评论保留在循环
- **WHEN** 模式中有 1 条未解决和 1 条已解决 outdated 评论，用户按 `s`
- **THEN** 循环在两条之间切换，已解决评论的信息卡沿用绿色 `✓ resolved` 已解决样式显示（与 active 已解决评论一致）

#### Scenario: 重新打开已解决 outdated
- **WHEN** 当前评论已解决 outdated，用户按 `x`
- **THEN** 该评论恢复未解决状态并持久化，类型仍为 outdated，计数不变，样式恢复常规（可挂载），当前条不变

#### Scenario: 进入模式优先未解决
- **WHEN** 当前文件同时存在已解决与未解决 outdated 评论，用户按 `m`
- **THEN** 模式首先选中 ID 最小的未解决 outdated 评论

#### Scenario: 只有已解决评论时进入模式
- **WHEN** 当前文件只有已解决 outdated 评论，用户按 `m`
- **THEN** 仍进入模式并选中第一条已解决评论（沿用已解决样式，绿色 `✓ resolved`），允许重新打开或删除
