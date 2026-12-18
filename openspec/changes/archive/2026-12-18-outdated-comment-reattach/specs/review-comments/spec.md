# Spec Delta

## ADDED Requirements

### Requirement: 评论稳定 ID 与完整行原文
系统 SHALL 为每条评论分配在当前仓库内唯一且稳定的评论 ID（如 `c1`、`c2`），评论改名、重新挂载或重新加载后 MUST 保持不变；评论 MUST 保存评论时目标代码行的完整原文（不包含行号前缀、ANSI 与 diff 标记，不因终端宽度或并排折行被截断）。重新加载与导出、发送 MUST 使用该完整原文判断评论状态并展示引用。评论 ID MUST 在状态写入后持续可用，供后续 diffwalk CLI 引用评论。

#### Scenario: 创建评论分配 ID 与完整原文
- **WHEN** 用户在 diff 代码行创建评论
- **THEN** 评论获得一个唯一 ID，并保存该代码行的完整原文；终端宽度不足以完整显示该行时保存的原文仍为完整一行

#### Scenario: 重新挂载后 ID 不变
- **WHEN** 用户把一条 outdated 评论重新挂载到新的代码行
- **THEN** 该评论沿用原 ID，不再获得新 ID

### Requirement: 评论 active 与 outdated 状态
系统 SHALL 在加载或刷新评论所在文件时，按当前比较范围的目标侧、旧侧内容核对每条评论：评论锚定的文件与行仍可定位，且该行当前完整原文与评论保存的原文一致时 MUST 为 active；锚定行原文被改写、锚定行被删除、文件不再参与当前比较或目标文件缺失时 MUST 为 outdated。系统 MUST NOT 自动把 outdated 评论重定位到其他行，MUST NOT 通过模糊匹配推断新的位置。outdated 是加载时按当前内容判定的状态，不是已解决；内容恢复一致后重新加载 MUST 恢复 active。outdated 评论 MUST NOT 作为评论卡片渲染在代码行下方。

#### Scenario: 内容未变化保持 active
- **WHEN** 评论保存后重新加载该文件，锚定行仍存在且原文一致
- **THEN** 评论保持 active 并显示在对应代码行下方

#### Scenario: 锚定行被改写或删除变为 outdated
- **WHEN** 评论保存后目标文件中该行被改写或删除，然后重新加载
- **THEN** 评论变为 outdated，不再显示在代码行下方

#### Scenario: 不做自动重定位
- **WHEN** 被评论行的原文在文件其他行出现，但原锚定行的内容已变化
- **THEN** 评论仍为 outdated，不自动挂到其他行

#### Scenario: 内容恢复后恢复 active
- **WHEN** 已变为 outdated 的评论对应行内容再次与保存的原文一致并重新加载
- **THEN** 评论恢复为 active

### Requirement: outdated 评论的发现与计数
系统 SHALL 让用户发现未解决的 outdated 评论：文件树页对存在未解决 outdated 评论的文件在状态区以警告样式显示 `!N`（N 为该文件未解决 outdated 评论数），diff 页页脚显示当前范围未解决 outdated 评论数（存在时显示 `K outdated`），重新加载后产生新的 outdated 评论时 MUST 在状态栏给出可见且包含数量的提示。树页与 diff 页的现有评论计数 MUST 继续统计全部评论（含 outdated），并同时区分已解决、未解决 active 与 outdated 数量。保存、重新挂载、标记已解决或删除评论后 MUST 立即刷新上述计数与提示。

#### Scenario: 树页显示 outdated 警告
- **WHEN** 某文件有 1 条未解决 active 评论与 1 条未解决 outdated 评论
- **THEN** 该文件状态区在评论计数外显示 `!1` 警告标记

#### Scenario: diff 页页脚显示 outdated 数量
- **WHEN** 当前范围存在 2 条未解决 outdated 评论，用户打开任一 diff 页
- **THEN** diff 页页脚显示 `2 outdated`

#### Scenario: 重新加载产生新 outdated 提示
- **WHEN** 用户刷新后有一条原本 active 的评论变为 outdated
- **THEN** 状态栏显示包含新变为 outdated 评论数量的提示

### Requirement: 人工重新挂载 outdated 评论
系统 SHALL 在 diff 页提供 `m` 键进入重新挂载模式，将当前文件最早创建的未解决 outdated 评论逐条重新挂载到当前 diff 的可评论行：模式下 MUST 显示被挂载评论的 ID 与正文提示，复用 diff 行光标移动；在可评论行按 `Enter` MUST 把该评论的锚点改为目标行的旧/新行号、更新完整原文与引用并恢复为 active 且持久化，目标行已有其他评论时 MUST 拒绝并保持重新挂载模式，`Esc` MUST 取消且不改变任何状态。重新挂载模式期间，`Enter` MUST NOT 打开评论编辑器，其他页面快捷键 MUST NOT 触发普通操作；当前文件没有未解决 outdated 评论时按 `m` MUST 给出提示且不进入模式。

#### Scenario: 重新挂载到新的代码行
- **WHEN** 当前文件有一条未解决 outdated 评论，用户按 `m` 后把光标移到新的可评论行并按 `Enter`
- **THEN** 该评论锚定到目标行并恢复 active，操作提示显示重新挂载后的行，评论卡片显示在目标行下方

#### Scenario: 目标行已有评论
- **WHEN** 重新挂载时目标行已存在另一条评论并按 `Enter`
- **THEN** 系统拒绝重新挂载并提示，原 outdated 评论保持不变，重新挂载模式保持

#### Scenario: 取消重新挂载
- **WHEN** 重新挂载模式下用户按 `Esc`
- **THEN** 退出重新挂载模式，评论锚点与 active/outdated 状态不变

#### Scenario: 没有 outdated 评论时进入
- **WHEN** 当前文件没有未解决 outdated 评论时用户按 `m`
- **THEN** 系统提示没有可重新挂载的评论，不进入重新挂载模式

#### Scenario: 模式内快捷键隔离
- **WHEN** 重新挂载模式打开时用户按 `i`、`x`、`d`、`y`、`Y` 或 `z`
- **THEN** 这些按键不触发编辑、解决、删除、导出、发送或折叠操作，只能移动光标、确认重新挂载或取消

### Requirement: 导出与发送只包含 active 评论
系统 SHALL 让评论导出与发送只包含当前比较范围内状态为 active 且未解决的评论，outdated 评论 MUST NOT 出现在导出内容、剪贴板、副本或发送文本中；导出与发送提示 MUST 说明被跳过的已解决与 outdated 评论数量。导出文本中每条评论的标题 MUST 包含稳定评论 ID（格式 `### [<id>] <行锚点>`），为后续 CLI 更新评论状态和回复保留引用；当前范围没有 active 未解决评论时 MUST NOT 改写剪贴板、副本或发送消息，并提示没有可导出/发送的评论且说明跳过的 outdated 数量。

#### Scenario: 跳过 outdated 评论导出
- **WHEN** 当前范围有 1 条 active 未解决评论与 1 条 outdated 未解决评论，用户按导出或发送键
- **THEN** 导出与发送文本只包含 active 评论，提示报告跳过了 1 条 outdated 评论

#### Scenario: 导出标题包含评论 ID
- **WHEN** 导出一条 ID 为 `c1` 的 active 评论
- **THEN** 其标题形如 `### [c1] new:42`，包含 ID 与行锚点

#### Scenario: 只有 outdated 评论时导出或发送
- **WHEN** 当前范围只有未解决 outdated 评论，用户按导出或发送键
- **THEN** 系统不写剪贴板、副本也不连接会话，提示没有可导出/发送的 active 评论并给出 outdated 数量

## MODIFIED Requirements

### Requirement: 评论随比较范围持久化
系统 SHALL 把评论保存到仓库 git 目录下的状态存储（`.git/diffwalk/state.json` 的评论区段），与审阅标记按相同的比较范围与比较模式隔离；以相同范围与模式重启后 MUST 恢复评论及其稳定 ID；切换源/目标 ref 或切换 two-dot/three-dot 时 MUST NOT 把其他范围的评论显示或导出到当前范围。文件内容之后发生变化时评论 MUST 保留（不自动删除），并在重新加载或打开文件时按内容判定为 active 或 outdated。持久化失败 MUST NOT 崩溃或阻塞界面，评论在当前会话内保持可用。

#### Scenario: 重启恢复评论
- **WHEN** 用户添加评论后退出，并以相同 ref 与比较模式重启
- **THEN** 该评论及其 ID 恢复，并按当前文件内容判定为 active 或 outdated

#### Scenario: 比较模式隔离
- **WHEN** 用户在 two-dot 模式添加评论后切换到 three-dot 模式
- **THEN** 当前范围不显示也不导出 two-dot 的评论，切回 two-dot 时原评论恢复

#### Scenario: 写入失败仍可用
- **WHEN** 状态文件所在目录不可写
- **THEN** 用户仍可在当前会话添加、查看与导出评论，界面不崩溃

### Requirement: 一键导出评论
系统 SHALL 在 diff 页与文件树页提供导出快捷键，把当前比较范围的 active 未解决评论按文件路径及行号排序生成 Markdown 文本（已解决与 outdated 评论 MUST NOT 出现在导出内容中）：头部 MUST 简洁包含仓库/服务名、源端标签、目标端标签、比较模式与导出评论数；评论 MUST 按文件分组，同一文件只出现一次路径标题，每条评论 MUST 包含稳定评论 ID、行号锚点（有新行号给 `new:<n>`，有旧行号给 `old:<n>`；缺失的一侧省略）、评论所针对的代码行原文与评论正文，不重复说明文件路径与多余措辞。导出 MUST 通过 OSC 52 写入系统剪贴板（在 tmux 中 MUST 使用 tmux 可识别的包装序列），并同时把同一文本保存到 `.git/diffwalk/comments.md`；界面 MUST 给出导出评论数与副本路径的可见提示。当前范围没有 active 未解决评论时 MUST NOT 改写剪贴板或副本，并提示无评论。

#### Scenario: 导出未解决评论
- **WHEN** 当前范围有两个文件的 active 未解决评论，用户在 diff 页或文件树页按导出键
- **THEN** 剪贴板收到按路径与行号排序且标题含评论 ID 的 Markdown 文本，`.git/diffwalk/comments.md` 写入相同内容，界面提示导出数量与文件路径

#### Scenario: 导出内容对 LLM 可读
- **WHEN** 导出某条针对修改后第 42 行的 active 评论 `c1`
- **THEN** 文本包含仓库名、两端标签与比较模式、文件路径、`### [c1] new:42`、该行代码原文以及完整评论正文

#### Scenario: 没有未解决评论
- **WHEN** 当前比较范围没有 active 未解决评论时用户按导出键
- **THEN** 系统提示没有可导出的评论，不发送剪贴板序列也不创建副本文件

#### Scenario: 副本写入失败
- **WHEN** 状态目录不可写但用户触发导出
- **THEN** 系统仍尝试写入剪贴板，并在提示中报告副本保存失败及原因

### Requirement: 发送评论到运行中的 Claude 会话
系统 SHALL 在 diff 页与文件树页提供发送快捷键（`Y`），把与导出一致的 Markdown 评论文本（仅 active 未解决评论）发送给用户选中的本机运行中 Claude Code 会话；发送 MUST 复用导出格式并把副本保存到 `.git/diffwalk/comments.md`。仅存在 outdated 或已解决评论时 MUST NOT 打开选择器或发送。运行中会话的发现、选择器与本地套接字投递协议见 `claude-session-send` 能力。

#### Scenario: 发送到指定会话
- **WHEN** 当前范围存在 active 未解决评论，用户按 `Y` 在会话选择器中选择一个运行中的会话并确认
- **THEN** 该会话收到包含评论 ID 的完整导出 Markdown 文本，`.git/diffwalk/comments.md` 保存相同内容，界面提示发送结果

#### Scenario: 没有未解决评论时发送
- **WHEN** 当前比较范围没有 active 未解决评论（含只有已解决或 outdated 评论）时用户按 `Y`
- **THEN** 系统提示没有可发送的评论，不打开选择器也不连接会话

### Requirement: 评论已解决
系统 MUST 支持在 diff 页把光标所在 active 评论标记为已解决/重新打开（`x`）；已解决评论 MUST 默认折叠并以已解决样式显示（展开时为 `✓ resolved · new 42`）且保持持久化，重新打开 MUST 恢复未解决状态，编辑评论 MUST 保留其已解决状态；outdated 评论不渲染为卡片，由重新挂载流程管理。`d` 删除当前行评论 MUST 需二次确认：首次按 `d` 不删除评论，状态栏显示确认提示（`delete comment? d confirm · any other key cancel`），再次按 `d` 才删除并持久化；按其他任意键 MUST 取消并提示 `delete cancelled`，取消键被消费、不再触发普通键位。diff 页页脚 MUST 显示评论总数，并在存在已解决或 outdated 评论时区分显示未解决与 outdated 数量；保存、标记、重新挂载或删除评论后 MUST 立即刷新行内展示与计数。

#### Scenario: 标记已解决并重新打开
- **WHEN** 用户把 diff 行光标移到有 active 评论的行并按 `x`
- **THEN** 评论默认折叠并以已解决样式标示，页脚区分已解决与未解决数量；再次按 `x` 恢复未解决状态

#### Scenario: 删除评论
- **WHEN** 用户把光标移到有 active 评论的行并连续按两次 `d`
- **THEN** 第一次按 `d` 仅显示确认提示且评论仍在；第二次按 `d` 后该行评论被删除并持久化，页脚评论数减一

#### Scenario: 取消删除
- **WHEN** 用户按 `d` 进入确认态后按其他任意键（如 `j` 或 `Esc`）
- **THEN** 评论保持不变，状态栏提示取消，取消键被消费（不触发该键的普通动作）

#### Scenario: 无评论时删除
- **WHEN** 光标所在行没有 active 评论时用户按 `d`
- **THEN** 不进入确认态，状态栏提示该行没有评论
