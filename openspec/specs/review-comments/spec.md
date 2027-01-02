# review-comments Specification

## Purpose

定义 diff 页行内评论的完整行为：可评论行与行锚点判定、多行评论编辑与删除、行内展示与已解决/删除，以及把当前比较范围的未解决评论一键导出为便于 LLM 修复的结构化文本（写入系统剪贴板并保存副本）。

## Requirements

### Requirement: 可评论行与行锚点
系统 SHALL 只允许在具有旧行号或新行号的 diff 代码行上添加评论；hunk 头、`\ No newline at end of file` 标记与原始 diff 元数据行 MUST NOT 可评论，在不可评论行触发评论 MUST 给出可见提示且不创建评论。每条评论 MUST 以文件路径、旧行号、新行号（可缺一）与评论时的代码行原文作为锚点；重渲染、切换整文件/hunk 或改变终端宽度后，评论 MUST 仍按行号锚定到同一代码行。并排布局中折行续行 MUST 继承前一行的行锚点；每条可评论行 MUST 最多保留一条评论。

#### Scenario: 在新增行添加评论
- **WHEN** 用户把 diff 行光标移到某条新增行并保存评论
- **THEN** 评论记录携带该文件路径、新行号与该行代码原文，且显示在该行下方

#### Scenario: 不可评论行
- **WHEN** 光标位于 hunk 头或 `\ No newline at end of file` 行时用户触发评论
- **THEN** 系统不创建评论，并显示该行不可评论的提示

#### Scenario: 重渲染后评论保持锚定
- **WHEN** 用户为某行添加评论后调整终端宽度使布局在统一与并排之间切换，或切换整文件/hunk 视图
- **THEN** 评论仍显示在具有相同旧/新行号的代码行下方

#### Scenario: 折行续行
- **WHEN** 并排布局中一条长代码行折叠为多行显示，光标位于续行并保存评论
- **THEN** 该评论锚定到该长代码行本身，而不是继承错误行号

### Requirement: 多行评论编辑
系统 SHALL 在 diff 页提供打开评论编辑器的快捷键（`i` 或双击代码行）：光标所在行无评论时打开空编辑器，已有评论时打开预填的编辑器；编辑器 MUST 内联显示在目标代码行下方并原位替换已有评论卡片。编辑器 MUST 支持多行输入（`Shift+Enter` 换行、退格删除、方向键与 Home/End 移动、粘贴多行文本）、`Enter` 保存、`Esc` 取消（保留 `Ctrl+S`/`Ctrl+J` 作为回退）；保存非空内容 MUST 写入或替换该行评论，保存空内容 MUST 删除该行评论。编辑期间可打印字符与页面快捷键 MUST 进入编辑器，鼠标事件 MUST NOT 触发页面操作或清空确认态，`Ctrl+C` MUST 仍按退出语义处理；取消 MUST 保持原有评论不变。编辑器内容与打开时不同（忽略首尾空白）时按 `Esc` MUST 需再次确认才丢弃：首次进入确认态并提示，再按 `Esc` 丢弃并关闭，按其他键取消确认并继续编辑（不写入）；内容未修改时 `Esc` MUST 直接关闭。

#### Scenario: 输入并保存多行评论
- **WHEN** 用户在可评论行按 `i` 打开编辑器，输入两行文字（`Shift+Enter` 换行）并按 `Enter` 保存
- **THEN** 评论被保存并以评论卡片显示在该行下方，编辑器关闭

#### Scenario: Esc 取消不保存
- **WHEN** 用户打开空编辑器但未输入任何内容后按 `Esc`，或已有评论未修改时按 `Esc`
- **THEN** 编辑器直接关闭，该行恢复打开前的状态（无评论或原评论卡片不变）

#### Scenario: 未保存修改退出需二次确认
- **WHEN** 用户在编辑器中输入或修改了内容后按 `Esc`
- **THEN** 首次按 `Esc` 不关闭编辑器且状态栏显示丢弃确认提示；再按 `Esc` 关闭编辑器且不保存并恢复原卡片；按其他键则取消确认、继续编辑且该键不写入文本

#### Scenario: 清空并保存删除评论
- **WHEN** 用户打开已有评论，删除全部文本后保存
- **THEN** 该行评论被删除，行下方评论行消失

#### Scenario: 输入隔离与粘贴
- **WHEN** 编辑器打开时用户输入 `q`、`c`、`y`、`/`、`?` 或粘贴包含换行的多行文本
- **THEN** 这些字符与换行进入编辑器内容，不触发退出、切换比较模式、导出或搜索

#### Scenario: 编辑期间鼠标隔离
- **WHEN** 评论编辑器打开（含已显示丢弃确认提示）时用户点击 ref chip、点击或滚轮滚动
- **THEN** 编辑器保持打开、确认提示不被清空，不打开选择器、不滚动页面

### Requirement: 评论编辑器软换行与编辑键
评论编辑器 MUST 像 Claude Code 的输入框一样按内容宽度软换行（优先在空格处断行、超长单词硬断）并随内容自动增高（有上限，且框架总高度不变），不得把长行直接水平裁掉。编辑器 MUST 支持常用编辑键：`Ctrl+A`/`Ctrl+E` 移动到行首/行尾，`Ctrl+←`/`Ctrl+→` 或 `Alt+←`/`Alt+→` 按词移动，`Ctrl+W`/`Alt+Backspace` 删除前一个词，`Alt+Delete` 删除后一个词，`Ctrl+U`/`Ctrl+K` 删除到行首/行尾，`Ctrl+Y` 粘贴上次删除文本；`↑`/`↓` MUST 按软换行后的视觉行移动并保持期望屏幕列。

#### Scenario: 长行软换行与自动增高
- **WHEN** 用户在编辑器里输入或粘贴超过编辑器宽度的长文本
- **THEN** 文本按宽度在视觉行内软换行而不是被裁掉，编辑器高度随之增长到上限，页面框架总高度保持不变

#### Scenario: 视觉行上下移动与按词编辑
- **WHEN** 光标位于软换行的最后一视觉行，用户按 `↑`，或使用 `Ctrl+W`、`Ctrl+U`、`Ctrl+K`、`Ctrl+Y`、`Ctrl+←`/`Ctrl+→`
- **THEN** `↑` 移到上一视觉行并保持期望屏幕列；删除类快捷键删除对应范围的文本，`Ctrl+Y` 恢复最近删除的文本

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

### Requirement: 评论随比较范围持久化
系统 SHALL 把评论、回复消息与解决记录保存到全局 SQLite 数据库（见 `comment-storage`），按仓库与审阅（MR）身份或非分支对比较的稳定 range key 隔离；以相同 MR 或范围重启后 MUST 恢复评论线程及其稳定 ID；切换 base/head ref、切换检出分支或切换 two-dot/three-dot 时 MUST NOT 把其他 MR 或范围的评论显示或导出到当前范围。文件内容之后发生变化时评论 MUST 保留（不自动删除），并在重新加载或打开文件时按内容判定为 active 或 outdated。TUI 的每次评论写操作前 MUST 从数据库重读当前范围，使 CLI/agent 进程写入的回复与解决状态不丢失并在界面可见；外部删除的评论 MUST 在重读后从界面移除，外部新增的评论 MUST 在重读或重载后按当前文件内容判定 active 或 outdated。持久化失败 MUST NOT 崩溃或阻塞界面，评论在当前会话内保持可用。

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

### Requirement: 发送评论到运行中的 Claude 会话
系统 SHALL 在 diff 页与文件树页提供发送快捷键（`Y`），把与导出一致的 Markdown 评论文本（仅 open 评论）发送给用户选中的本机运行中 Claude Code 会话；发送 MUST 复用导出格式并把副本保存到 `.git/diffwalk/comments.md`。范围没有 open 评论时 MUST NOT 打开选择器或发送。运行中会话的发现、选择器与本地套接字投递协议见 `claude-session-send` 能力。

#### Scenario: 发送到指定会话
- **WHEN** 当前范围存在 open 评论，用户按 `Y` 在会话选择器中选择一个运行中的会话并确认
- **THEN** 该会话收到包含评论 ID 的完整导出 Markdown 文本，`.git/diffwalk/comments.md` 保存相同内容，界面提示发送结果

#### Scenario: 没有未解决评论时发送
- **WHEN** 当前比较范围没有 open 评论（只有 resolved 或 outdated 评论）时用户按 `Y`
- **THEN** 系统提示没有可发送的评论，不打开选择器也不连接会话

### Requirement: 一键导出评论
系统 SHALL 在 diff 页与文件树页提供导出快捷键，把当前比较范围的 open 评论按文件路径及行号排序生成 Markdown 文本（resolved 与 outdated 评论 MUST NOT 出现在导出内容中）：头部 MUST 简洁包含仓库/服务名、完整 scope 键、base 标签、head 标签、比较模式与导出评论数；并 MUST 给出带完整 scope 键的 `diffwalk comment list --scope <key>` 提示行，使接收方无需猜测 `--scope` 参数。评论 MUST 按文件分组，同一文件只出现一次路径标题，每条评论 MUST 包含稳定评论 ID、行号锚点（有新行号给 `new:<n>`，有旧行号给 `old:<n>`；缺失的一侧省略）、评论所针对的代码行原文与评论正文，不重复说明文件路径与多余措辞。导出 MUST 通过 OSC 52 写入系统剪贴板（在 tmux 中 MUST 使用 tmux 可识别的包装序列），并同时把同一文本保存到 `.git/diffwalk/comments.md`；界面 MUST 给出导出评论数与副本路径的可见提示，并在存在跳过评论时以不重叠的三类型口径报告（`(M resolved, K outdated skipped)`，`resolved` 只计非 outdated 的已解决，`outdated` 计全部 outdated）。当前范围没有 open 评论时 MUST NOT 改写剪贴板或副本，并提示没有可导出的 open 评论及跳过的数量。

#### Scenario: 导出未解决评论
- **WHEN** 当前范围有两个文件的 open 评论，用户在 diff 页或文件树页按导出键
- **THEN** 剪贴板收到按路径与行号排序且标题含评论 ID 的 Markdown 文本，`.git/diffwalk/comments.md` 写入相同内容，界面提示导出数量与文件路径

#### Scenario: 导出内容对 LLM 可读
- **WHEN** 导出某条针对修改后第 42 行的 open 评论 `7k2m6qxa`
- **THEN** 文本头部包含 `scope: <完整键>` 与 `list with: diffwalk comment list --scope <完整键>`，并包含仓库名、两端标签、比较模式、文件路径、`### [7k2m6qxa] new:42`、该行代码原文以及完整评论正文

#### Scenario: 发送文本携带 scope
- **WHEN** 用户把评论发送到运行中的 Claude 会话
- **THEN** 发送文本与导出文本使用同一格式，头部包含完整 `scope:` 与 `list with` 行

#### Scenario: 没有未解决评论
- **WHEN** 当前比较范围没有 open 评论时用户按导出键
- **THEN** 系统提示没有可导出的评论，不发送剪贴板序列也不创建副本文件

#### Scenario: 副本写入失败
- **WHEN** 状态目录不可写但用户触发导出
- **THEN** 系统仍尝试写入剪贴板，并在提示中报告副本保存失败及原因

### Requirement: 评论编辑器让出终端鼠标
评论编辑器打开时系统 MUST 向终端关闭鼠标上报，使终端原生文本选择/复制可用；编辑器关闭（保存、取消或确认丢弃）时 MUST 恢复鼠标上报。编辑器打开期间若仍有已排队的鼠标事件到达，MUST 继续按既有规则忽略，不得触发页面操作或清空丢弃确认态。

#### Scenario: 打开编辑器关闭鼠标上报
- **WHEN** 用户在可评论行按 `i` 或双击无评论代码行打开评论编辑器
- **THEN** 系统发出关闭终端鼠标上报的命令，终端原生拖选可用

#### Scenario: 关闭编辑器恢复鼠标上报
- **WHEN** 编辑器通过保存、取消或确认丢弃关闭
- **THEN** 系统发出恢复鼠标上报的命令，之后的悬停、点击与滚轮行为与打开前一致

#### Scenario: 不可评论行不改变鼠标上报
- **WHEN** 用户在不可评论行触发评论
- **THEN** 只显示提示，不打开编辑器也不关闭鼠标上报

#### Scenario: 编辑器打开期间到达的鼠标事件被忽略
- **WHEN** 编辑器打开且输入缓冲区中已有排队的点击、滚轮或悬停事件到达
- **THEN** 编辑器保持打开、确认提示不被清空，不打开选择器、不滚动页面

### Requirement: 评论编辑器内联跟随代码行
系统 SHALL 把评论编辑器作为 diff 显示列表中的内联框渲染在目标代码行下方（折行代码行位于该行组最后一个显示行之后）；编辑器打开时 MUST 替换该行原有的评论卡片，保存或取消后 MUST 恢复为评论卡片或原状态；diff 页视口高度 MUST 不因编辑器打开而缩小。编辑器随内容软换行增高并保持在上限内，视口 MUST 保证当前代码行与编辑器同时可见（或尽量保持当前行与光标所在输入行可见）。

#### Scenario: 新建评论在目标行下方打开编辑器
- **WHEN** 用户在无评论的代码行按下 `i` 或双击
- **THEN** 编辑器内联出现在该代码行下方，而不是页面底部；代码行仍保持可见

#### Scenario: 编辑已有评论时替换卡片
- **WHEN** 某代码行已有评论且用户按 `i` 打开编辑器
- **THEN** 编辑期间该行只显示编辑器，不重复显示评论卡片；保存后恢复为更新后的评论卡片

#### Scenario: 取消后恢复卡片
- **WHEN** 编辑已有评论时按 `Esc` 取消（含二次确认丢弃）
- **THEN** 编辑器消失，该行恢复显示原评论卡片

#### Scenario: 长评论增高与可见性
- **WHEN** 编辑器内容增长到多行（含软换行）
- **THEN** 内联编辑器高度随之增长到上限，页面框架总高度不变，光标所在代码行与编辑器输入区域保持在可见范围内

#### Scenario: 折行代码行的编辑器位置
- **WHEN** 在并排布局中为一条折成多个显示行的代码行打开编辑器
- **THEN** 编辑器只出现在该行组最后一个显示行下方一次，不会出现在续行之间

### Requirement: 评论框与编辑器按主题配色
系统 SHALL 参考 delta 的 GitHub 评论配色并按当前主题为评论卡片与编辑器使用对应的评论背景：深色主题评论背景 MUST 为 `#161b22`，浅色主题评论背景 MUST 为 `#f6f8fa`；评论边框、标题元信息、折叠标记、悬停底色与编辑器光标块 MUST 使用与该评论背景对比清晰且区别于普通 diff 行的配色。评论卡片与编辑器 MUST 使用同一套评论配色；背景 MUST 填满框内区域并使用 true-color ANSI 序列输出。

#### Scenario: 深色主题评论底色
- **WHEN** 当前主题为 `dark` 且渲染评论卡片或编辑器
- **THEN** 卡片正文行与编辑器输入行的内部背景使用 `#161b22`（`48;2;22;27;34`）且填满左右边框之间

#### Scenario: 浅色主题评论底色
- **WHEN** 当前主题为 `light` 且渲染评论卡片或编辑器
- **THEN** 卡片正文行与编辑器输入行的内部背景使用 `#f6f8fa`（`48;2;246;248;250`）且填满左右边框之间

#### Scenario: 评论悬停与光标样式
- **WHEN** 鼠标悬停在评论卡片上，或评论编辑器光标位于输入行
- **THEN** 评论悬停底色与普通评论底色不同但保持同色系；编辑器光标块使用区别于评论背景的选中/光标底色且文字保持可读

### Requirement: 评论稳定 ID 与完整行原文
系统 SHALL 为每条评论分配在全局数据库中唯一且稳定的评论 ID（8 位小写 base32 随机串，如 `7k2m6qxa`，无固定前缀），评论编辑、回复、解决/重新打开、重新挂载或重新加载后 MUST 保持不变；评论 MUST 保存评论时目标代码行的完整原文（不包含行号前缀、ANSI 与 diff 标记，不因终端宽度或并排折行被截断）。重新加载与导出、发送 MUST 使用该完整原文判断评论状态并展示引用。评论 ID MUST 在写入数据库后持续可用，供 `diffwalk comment` CLI 引用评论。

#### Scenario: 创建评论分配 ID 与完整原文
- **WHEN** 用户在 diff 代码行创建评论
- **THEN** 评论获得一个形如 `7k2m6qxa` 的唯一 ID，并保存该代码行的完整原文；终端宽度不足以完整显示该行时保存的原文仍为完整一行

#### Scenario: 重新挂载后 ID 不变
- **WHEN** 用户把一条 outdated 评论重新挂载到新的代码行
- **THEN** 该评论沿用原 ID，不再获得新 ID

### Requirement: 评论 active 与 outdated 状态
系统 SHALL 在加载或刷新评论所在文件时，按当前 MR 的基线侧与 head 侧内容核对每条评论：评论锚定的文件与行仍可定位、该行当前完整原文与评论保存的原文一致、且评论锚定侧的 blob hash 与创建时记录一致时 MUST 为 active；锚定侧 blob hash 变化、锚定行原文被改写、锚定行被删除、文件不再参与当前比较或 head 文件缺失时 MUST 为 outdated。系统 MUST NOT 自动把 outdated 评论重定位到其他行，MUST NOT 通过模糊匹配推断新的位置。outdated 是加载时按当前内容判定的状态，不是已解决；内容恢复一致且锚定侧 blob 与记录一致后重新加载 MUST 恢复 active。outdated 评论 MUST NOT 作为评论卡片渲染在代码行下方。创建与重新挂载评论时 MUST 记录当时锚定侧文件的 blob hash（新侧评论记 head 侧，旧侧评论记基线/base 侧），重新挂载到新行时 MUST 更新为该行所在锚定侧当前的 blob hash。

#### Scenario: 内容未变化保持 active
- **WHEN** 评论保存后重新加载该文件，锚定行原文一致且锚定侧 blob hash 未变
- **THEN** 评论保持 active 并显示在对应代码行下方

#### Scenario: 锚定行被改写或删除变为 outdated
- **WHEN** 评论保存后 head 文件中该行被改写或删除，然后重新加载
- **THEN** 评论变为 outdated，不再显示在代码行下方

#### Scenario: 行偏移后不再静默锚错行
- **WHEN** 评论保存后锚定侧文件在评论行上方插入了行，使原锚定行的文本出现在新的行号上，然后重新加载
- **THEN** 该评论锚定侧 blob hash 已变化、判定为 outdated，不静默保持 active 并指向其他行

#### Scenario: 不做自动重定位
- **WHEN** 被评论行的原文在文件其他行出现，但原锚定行的内容已变化
- **THEN** 评论仍为 outdated，不自动挂到其他行

#### Scenario: 重新挂载后记录新 blob
- **WHEN** 用户把一条 outdated 评论重新挂载到当前文件的另一行
- **THEN** 该评论记录 head 行锚定侧当前的 blob hash，随后 reload 保持 active

#### Scenario: 内容恢复后恢复 active
- **WHEN** 已变为 outdated 的评论对应行内容再次与保存的原文一致，且锚定侧 blob hash 恢复为创建时记录的值并重新加载
- **THEN** 评论恢复为 active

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
系统 SHALL 在 diff 页提供 `m` 键进入 outdated 评论处理模式，逐条展示当前文件 outdated 评论（按创建顺序，含已解决评论）：底部信息卡 MUST 显示当前评论的 ID、序号 `i/n`、原行标签、原代码引用与完整线程正文；任何定位到可评论行的操作（键盘移动或鼠标单击）MUST 进入预挂载并在目标行下方显示预览卡，`Enter` MUST 把当前评论重挂到预挂载行并恢复 active、持久化，目标行已有其他评论时 MUST 拒绝并保持模式；`}` MUST 跳过并切下一条、`{` 切上一条，`x` MUST 在当前条上切换 resolved 状态并**留在当前条**（不跳转、不退出模式），`d` MUST 经二次确认后删除当前评论；只有 `Enter` 挂载与 `d` 删除使当前评论离开 outdated 列表，成功后 MUST 自动加载下一条剩余 outdated 评论，没有剩余时退出模式；`Esc`/`q` MUST 取消预挂载或退出模式；模式期间 `Enter` MUST NOT 打开评论编辑器，其他页面快捷键 MUST NOT 触发普通操作；当前文件没有 outdated 评论时按 `m` MUST 提示且不进入模式。重新挂载 MUST 更新锚点与 blob hash 但保留线程的全部消息与 ID；在模式中解决/重新打开 MUST 记录当前操作者。外部重读使当前评论已不存在或不再属于 outdated 列表时，模式 MUST 自动切到下一条剩余 outdated 评论（优先未解决），没有剩余时退出模式。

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

### Requirement: 导出与发送只包含 active 评论
系统 SHALL 让评论导出与发送只包含当前比较范围内类型为 open 的评论，resolved 与 outdated 评论 MUST NOT 出现在导出内容、剪贴板、副本或发送文本中；导出与发送提示 MUST 按三类型不重叠地说明被跳过的 resolved 与 outdated 评论数量（`resolved` 只计非 outdated 的已解决，`outdated` 计全部 outdated）。导出文本中每条评论的标题 MUST 包含稳定评论 ID（格式 `### [<id>] <行锚点>`），正文 MUST 包含线程全部消息与作者，并 MUST 附带 `diffwalk comment reply/resolve` CLI 提示，供 agent 回复、解决或保持打开；当前范围没有 open 评论时 MUST NOT 改写剪贴板、副本或发送消息，并提示没有可导出/发送的 open 评论且说明跳过的数量。

#### Scenario: 跳过 outdated 评论导出
- **WHEN** 当前范围有 1 条 open 评论与 1 条 outdated 评论，用户按导出或发送键
- **THEN** 导出与发送文本只包含 open 评论，提示报告跳过了 1 条 outdated 评论

#### Scenario: 导出标题包含评论 ID
- **WHEN** 导出一条 ID 为 `7k2m6qxa` 的 open 评论
- **THEN** 其标题形如 `### [7k2m6qxa] new:42`，包含 ID 与行锚点

#### Scenario: 导出包含回复与 CLI 提示
- **WHEN** 导出一条已有 Claude 回复的 open 评论
- **THEN** 导出文本按消息顺序显示根评论与回复的作者与正文，并在头部提示 `diffwalk comment reply <id> --as <name> --message ...` 与 `diffwalk comment resolve <id> --as <name>`

#### Scenario: 只有 outdated 评论时导出或发送
- **WHEN** 当前范围只有 outdated 评论，用户按导出或发送键
- **THEN** 系统不写剪贴板、副本也不连接会话，提示没有可导出/发送的 open 评论并给出 outdated 数量

### Requirement: outdated 评论处理模式鼠标与预挂载
outdated 评论处理模式（`m`，见前置 change）中系统 SHALL 启用鼠标：滚轮 MUST 只滚动 diff 视图且不移动光标、不改变预挂载；单击可评论行 MUST 移动光标并进入预挂载，预挂载状态下移动光标或单击其他可评论行 MUST 让预挂载跟随；单击不可评论或已有其他评论的行 MUST 提示拒绝且不改变预挂载；双击可评论行 MUST 直接完成当前评论的重新挂载，不保留预挂载确认阶段。存在预挂载时按 `Enter` MUST 挂载预挂载行、按 `Esc` MUST 只取消预挂载并回到信息卡状态；没有预挂载时 `Esc` MUST 退出模式。模式内鼠标 MUST NOT 触发 ref chip 切换、quick 按钮、编辑器或折叠。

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

### Requirement: outdated 模式统一预挂载挂载路径
outdated 评论处理模式中，系统 SHALL 统一键盘与鼠标的挂载路径：任何定位到可评论行的操作（键盘 `↑↓`/`j k`/分页/`g G` 移动或鼠标单击）MUST 进入预挂载并在该行下方显示预览卡；`Enter` MUST 始终确认挂载当前预挂载目标；双击可评论行 MUST 等价于「定位并确认」，直接挂载；光标落到不可评论行或已有其他评论的行时 MUST 清除预挂载并回到底部信息卡并提示原因；`Esc` 在预挂载状态 MUST 只取消预挂载，在无预挂载时 MUST 退出模式；已解决（resolved）outdated 评论 MUST NOT 被挂载或预挂载（拒绝并提示）。重读发现当前待处理评论已被外部删除或不再属于 outdated 列表时，挂载确认与双击路径 MUST 自动切到下一条剩余 outdated 评论或退出模式，MUST NOT 停留在失效条目并给出 `cannot reattach here`。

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

#### Scenario: 模式中当前评论被外部删除后确认挂载
- **WHEN** 模式中当前评论被 CLI 删除后用户按 `Enter` 或双击可评论行
- **THEN** 模式自动切到下一条剩余 outdated 评论或退出，不停留在失效 ID，也不显示误导性的 `cannot reattach here`

### Requirement: 已解决 outdated 评论留在模式循环中
outdated 评论处理模式的循环列表 MUST 包含当前文件所有 outdated 评论（已解决与未解决，按创建顺序）；进入模式时 MUST 优先选中第一条未解决 outdated 评论（若全部已解决则选中第一条已解决）；已解决评论的信息卡 MUST 沿用现有已解决样式（绿色 `✓ resolved` 标记 + 暗色行号标签，卡片配色与其他评论一致，不新增特殊只读配色），表示已处理；在已解决评论上 `x` MUST 重新打开为未解决 outdated 并保持当前条（持久化，清空解决人，恢复可挂载），`d` MUST 删除，`}`/`{` MUST 正常跳过切换；outdated 计数（树页 `!N`、diff 页 `K outdated`）MUST 统计全部 outdated 评论（含已解决 outdated），与模式循环总数一致；导出/发送 MUST 继续跳过所有 outdated 评论。

#### Scenario: 已解决评论保留在循环
- **WHEN** 模式中有 1 条未解决和 1 条已解决 outdated 评论，用户按 `}`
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

### Requirement: 评论三类型计数规则
评论计数 MUST 统一为三种互斥类型并满足恒等式 `total = open + resolved + outdated`：`open` 为既非 outdated 也未 resolved 的评论；`resolved` 为非 outdated 且已 resolved 的评论；`outdated` 为所有 outdated 评论（无论是否 resolved）。所有界面、导出/发送跳过统计与 outdated 模式循环 MUST 只使用这一套口径，MUST NOT 出现 `unresolved` 等与 `open` 重叠的计数词；`!N`、`K outdated` 与模式循环总数 MUST 均等于对应范围或文件的 `outdated` 总数。已解决 outdated 评论归入 `outdated` 类型，不重复计入 `resolved`。计数、outdated 判定与导出格式 MUST 由不依赖终端界面的评论领域层计算（见 `comment-domain`）。

#### Scenario: 三类型恒等
- **WHEN** 范围包含 4 条 open、1 条 active 已解决、3 条 outdated（其中 1 条已解决）
- **THEN** 各处计数统一显示 `8 comments (4 open, 1 resolved, 3 outdated)`，8 = 4 + 1 + 3；`!N`/`K outdated` 与 outdated 模式循环总数均为 3

#### Scenario: 未解决词不再出现
- **WHEN** 任一页面显示评论计数或导出/发送提示
- **THEN** 使用 `open`、`resolved`、`outdated` 三种类型词，不出现 `unresolved` 或 `active` 计数词

### Requirement: 评论编辑器按键说明
系统 SHALL 在帮助页与 `diffwalk help keys` 中准确说明评论与回复编辑器按键：`Enter` 保存，`Shift+Enter` 换行，`Ctrl+J` 为终端无法上报 `Shift+Enter` 时的换行回退，`Ctrl+S` 与 `Enter` 等价；新建/编辑评论编辑器的内容保存根消息（空内容删除评论），回复编辑器保存后追加消息而不替换根消息、空回复 MUST 不追加并关闭编辑器。

#### Scenario: 键位说明准确
- **WHEN** 查看帮助页或 `diffwalk help keys`
- **THEN** 列出回复键与编辑器键位，回复编辑器空内容不追加消息的说明与实际行为一致

### Requirement: 审阅（MR）身份
系统 SHALL 为不同分支的分支对比较建立审阅（MR）身份：当 base 端带有分支名且 head 端是另一个分支（分支引用，或检出分支上的 working tree，无论是否固定到该分支的某个 commit）时，评论与审阅标记按 `(比较模式, base 分支名, head 分支名)` 归为同一个 MR；固定到分支上的历史提交、在 working tree 与分支 tip 之间切换、分支推进（新提交、fetch、rebase）MUST NOT 改变 MR 键。同一分支的比较（包括固定 commit 的 `HEAD~n..HEAD` 与两端同为该分支）MUST 使用按解析后 commit 计算的 stable range key；head 为 detached HEAD 的 working tree、base 端没有分支名（纯 commit ref）时同样 MUST 使用 range key，MUST NOT 与任何 MR 共享评论。range 键的 head 端为 working tree 时 MUST 记为 `WT`（不再携带 HEAD hash），base 端为解析后 commit，head 端为 commit 时用 hash。two-dot 与 three-dot 模式 MUST 各自拥有独立的 MR 评论集。切换检出的 feature 分支或改变分支对 MUST NOT 显示或导出其他 MR 的评论。

#### Scenario: 同一分支对的多入口归为同一 MR
- **WHEN** 用户先以 base `origin/master`、head working tree（检出 `feature/x`）添加评论，随后改为选择 `origin/master` 与 `feature/x` 分支 tip，再重启重新打开 working tree 目标
- **THEN** 三个入口加载到同一个 MR 的同一组评论与审阅标记

#### Scenario: base 或 head 固定到分支上的历史提交仍属同一 MR
- **WHEN** 用户以 `origin/master@5b914ab` 固定 base、head 为 `feature/x` 的 working tree 或分支 tip（或固定到该分支上的某个提交）
- **THEN** 所有组合加载同一个 MR 的评论与审阅标记；分支前进后 scope 键保持不变

#### Scenario: 同分支固定提交走 range 键
- **WHEN** 用户运行快捷项 `HEAD~1..HEAD` 或同一分支内固定 base 提交到工作区
- **THEN** scope 键为解析后 commit range（如 `F1..F2` 或 `F1..WT`），不并入 `branch...branch` MR

#### Scenario: working tree 使用 WT 键
- **WHEN** base 无分支名（如 CLI 传入纯 commit hash）且 head 为 working tree，或比较处于 detached HEAD 的 working tree
- **THEN** scope 键以 `..WT` 结尾，不包含 HEAD hash，提交后键不变

#### Scenario: 切换 feature 分支隔离评论
- **WHEN** 用户在 `feature/x` 的 working tree 上添加评论后检出 `feature/y`
- **THEN** 当前 MR 不显示也不导出 `feature/x` 的评论，切回 `feature/x` 时原评论恢复

#### Scenario: 比较模式仍隔离
- **WHEN** 用户在三 dot 模式添加评论后切换到 two-dot 模式
- **THEN** 当前 MR 不显示也不导出 three-dot 的评论，切回 three-dot 时原评论恢复

#### Scenario: 非分支对比较不共享评论
- **WHEN** head 是 detached HEAD 的 working tree，或 base 端没有分支名
- **THEN** 评论按解析后的 commit 对（working tree 用 `WT`）存储，不与同名的分支 MR 混用

### Requirement: MR 基线追踪与前进提示
系统 SHALL 为每个 MR 记录上次加载时生效的比较基线 commit：two-dot 为 base 解析的 commit，three-dot 为 base 与 head 的 merge-base。重新加载时若基线 commit 发生变化（例如 fetch 或 base 分支前进），MUST 在状态栏给出可见提示，包含旧、新基线短 hash 与被重新校验的评论数量，且 MUST NOT 静默更新记录而不提示。基线未变时 MUST NOT 给出该提示。基线变化时仅锚定侧 blob 发生变化的评论 MUST 被标记为 outdated，锚定侧 blob 未变且引用文本一致的评论 MUST 保持 active。

#### Scenario: 基线前进给出提示
- **WHEN** MR 已记录基线 commit `a1b2c3`，fetch 后 base 分支前进到 `d4e5f6`，用户重新加载
- **THEN** 状态栏提示基线已前进（含旧、新短 hash 与重新校验的评论数量），MR 记录更新为新基线，未被 base 变化影响的评论保持 active

#### Scenario: 基线未变不提示
- **WHEN** 用户按重新加载且基线 commit 未变化
- **THEN** 不出现基线前进提示

### Requirement: 评论卡片正文按词软换行
评论卡片、outdated 底部信息卡与预挂载预览卡的正文换行 MUST 以词边界为优先：一行文本超出可用宽度时 MUST 在最后一个能容纳的空格处断行，而不是从单词中间切断；单个词（或连续非空格文本）本身超过整行宽度时才 MUST 按宽度硬断。作者原有的换行 MUST 被保留，引用块每行 MUST 保持 `> ` 前缀，所有输出行宽度 MUST 不超过卡片内容宽度。

#### Scenario: 英文长句在词边界断行
- **WHEN** 评论正文包含超出卡片宽度的英文句子
- **THEN** 换行发生在词与词之间，不出现被截成两半的单词

#### Scenario: 超长单词硬断
- **WHEN** 评论正文包含长度超过卡片内容宽度的无空格单词
- **THEN** 该单词按宽度被硬断成多行，每行不超过内容宽度

#### Scenario: 引用块保持前缀
- **WHEN** outdated 信息卡或预览卡渲染原代码引用行且需要换行
- **THEN** 每一续行仍以 `> ` 开头

### Requirement: 评论编辑器未保存修改的退出确认
内联评论与回复编辑器打开且文本已修改时，`Ctrl+C` 首次 MUST 只显示退出确认提示而不退出，再次 `Ctrl+C` MUST 退出 diffwalk，任意其他键 MUST 取消确认并停留在编辑器继续编辑；文本未修改时 `Ctrl+C` MUST 直接退出。该确认 MUST 与 `Esc` 的丢弃确认相互独立且互不叠加。

#### Scenario: 已修改回复编辑器按 Ctrl+C
- **WHEN** 回复编辑器中有未保存文本，用户按一次 `Ctrl+C`
- **THEN** 编辑器保持打开，状态栏显示退出确认提示，不退出程序

#### Scenario: 再次 Ctrl+C 确认退出
- **WHEN** 退出确认显示后用户再次按 `Ctrl+C`
- **THEN** diffwalk 退出

#### Scenario: 其他键取消退出确认
- **WHEN** 退出确认显示后用户按任意其他键
- **THEN** 确认取消，该键不进入编辑器文本，编辑器继续编辑

#### Scenario: 未修改编辑器按 Ctrl+C
- **WHEN** 编辑器打开且文本未修改，用户按 `Ctrl+C`
- **THEN** 立即退出 diffwalk

### Requirement: 评论编辑器撤销与重做
评论编辑器 SHALL 支持撤销（`Ctrl+Z`）与重做（`Ctrl+Shift+Z`，由键解码合成 `KeyCtrlZ`+Alt）：每次修改（键入/粘贴、换行、Backspace/Delete、词删除、行 kill、yank）前记录快照（文本行与光标），连续键入合并为一步，遇到光标移动、换行、删除、撤销/重做等边界时结束分组；撤销恢复上一快照并把当前状态压入重做栈，重做反向恢复；新修改 MUST 清空重做栈；撤销栈 MUST 有上限（200 步，超出丢最旧）。空栈的撤销/重做 MUST 为 no-op。撤销后文本与打开时一致时 `dirty()` MUST 为 false（Esc 不再要求丢弃确认）。键位单一来源表 MUST 新增 `editor-undo` 与 `editor-redo` 条目并同步到帮助页、`diffwalk help keys` 与 README。

#### Scenario: 连续键入一次撤销
- **WHEN** 编辑器内连续键入三个字符后按 `Ctrl+Z`
- **THEN** 三个字符一次全部撤销，光标回到键入前位置；再按 `Ctrl+Z` 回到更早状态

#### Scenario: 重做与新编辑清空重做
- **WHEN** 撤销后按 `Ctrl+Shift+Z`，再键入新字符后再次撤销到分叉点
- **THEN** 第一次重做恢复被撤销文本；新键入清空重做栈，之后不能重做旧分支

#### Scenario: 删除操作可撤销且分组边界正确
- **WHEN** 键入文字、按 `Shift+Enter` 换行、再删除一行后分别按 `Ctrl+Z`
- **THEN** 每次撤销只回退最近一步（删除 → 换行 → 键入），光标随快照恢复

### Requirement: 评论编辑器支持 Ctrl+O 外部编辑器
根评论与回复内联编辑器 SHALL 在输入 `Ctrl+O` 时把当前缓冲文本写入 0600 权限临时文件并按 `$VISUAL` 优先于 `$EDITOR` 的命令（shell 风格引号切分，首 token 为程序，其余为参数）追加文件路径后通过释放终端的方式运行外部编辑器；外部编辑器退出后 MUST 重新发送增强键盘启用序列以恢复 Shift+Enter/Ctrl+Shift+Z 报告。外部编辑器退出后 MUST 读回文件、规范化换行并去控制字符：文本与当前缓冲不同时 MUST 作为一次可撤销编辑写入缓冲（`Ctrl+Z` 一次整体回退，撤销栈保留、重做栈清空），光标置于末尾并提示 `updated from editor`；文本未变时 MUST 提示 `no changes from editor` 且不新增撤销步；启动或读回失败时 MUST 提示 `editor failed: <err>` 并保留原文本；外部编辑结束后临时文件 MUST 删除。`$VISUAL` 与 `$EDITOR` 均为空时 MUST 不创建临时文件并在状态栏提示 `set VISUAL or EDITOR to open an external editor`。外部编辑器运行期间与返回后编辑器 MUST 保持打开及原模式（含回复历史与标题信息），运行期间到达的按键 MUST 被丢弃，确认态（discard/quit）下 `Ctrl+O` MUST 被消费且保持确认提示；键位单一来源表 MUST 新增 `editor-external`（`Ctrl+O`）并同步帮助页、`diffwalk help keys` 与 README。

#### Scenario: 外部编辑后回填且可撤销
- **WHEN** 用户在内联编辑器输入草稿后按 `Ctrl+O`，`$EDITOR` 把临时文件改写为 `longer body` 并正常退出
- **THEN** 编辑器缓冲变为 `longer body`，状态栏提示 `updated from editor`，临时文件已删除；一次 `Ctrl+Z` 恢复原草稿，按 `Enter` 则保存 `longer body`

#### Scenario: 未设置编辑器与环境选择
- **WHEN** `$VISUAL` 与 `$EDITOR` 都未设置时按 `Ctrl+O`，或 `$VISUAL="code --wait"` 时按 `Ctrl+O`
- **THEN** 前者提示 `set VISUAL or EDITOR to open an external editor` 且缓冲不变；后者以 `code --wait <tmpfile>` 启动并优先于 `$EDITOR`

#### Scenario: 无改动与失败保留原文本
- **WHEN** 外部编辑器未修改文件，或外部命令返回非零退出码
- **THEN** 前者提示 `no changes from editor` 且不产生撤销步；后者提示 `editor failed: <err>` 且缓冲内容不变

### Requirement: 评论总览排序键与 CLI 语义一致

评论总览页的排序键语义 MUST 与 CLI 一致：状态划分使用同一套三态（outdated 优先于 resolved，open 为未解决且未 outdated）；`replies` 按线程消息数降序；排序循环的往返与 `--sort`/`--reverse` 的平手规则对应（总览页平手回退 path 顺序，无 reverse 概念）。

#### Scenario: 三态判定一致
- **WHEN** 文件行已变更导致评论 outdated 但未 resolved，用户切到 open 排序
- **THEN** 该评论按 outdated 处理，不排在 open 组内，outdated 排序时排最前
