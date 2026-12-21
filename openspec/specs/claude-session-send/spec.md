# claude-session-send Specification

## Purpose

把当前比较范围导出的评论文本发送到本机**已经在运行**的 Claude Code 会话：发现运行中的会话、提供会话选择器、通过本地跨会话消息 socket 投递，并处理无会话、会话不可达、消息过大与协议不兼容等情况。不启动或恢复任何新的 Claude 进程。

## Requirements

### Requirement: 发现运行中的 Claude 会话
系统 SHALL 从 Claude Code 的会话登记目录（`$CLAUDE_CONFIG_DIR/sessions`，未设置时 `~/.claude/sessions`）读取运行中的会话记录，并只保留仍存活的进程（按记录的 `pid` 与 `procStart` 校验）、不是备用池（`spare` 为真）、且提供了存在的本地 `messagingSocketPath` 与对应令牌记录（`<pid>.<sha256(socketPath)>.key` 中的 `peerToken`）的会话。每个会话 MUST 提供显示名称（名称或会话 ID 前 8 位）、工作目录、状态（如 idle/busy/waiting）与会话 ID；当前仓库工作目录匹配的会话 MUST 排在其他会话之前。登记目录缺失、不可读或无会话时 MUST 返回空列表而不报错。

#### Scenario: 列出运行中的会话
- **WHEN** 用户打开 Claude session 选择器且本机有两个存活会话与一个备用池会话
- **THEN** 选择器只列出两个存活会话，不显示备用池会话，当前仓库的会话排在最前

#### Scenario: 过期登记被忽略
- **WHEN** 登记目录中存在记录指向已退出进程或套接字已不存在的会话
- **THEN** 该会话不出现在选择器中

#### Scenario: 没有运行中的会话
- **WHEN** 本机没有任何符合条件的运行中会话
- **THEN** 选择器显示无可用会话的说明与返回提示，不崩溃、不尝试启动新进程

### Requirement: 会话选择器页面
系统 SHALL 在 diff 页与文件树页提供发送快捷键（`Y`）打开 Claude session 选择器页面；该页面 MUST 使用统一页面框架，支持上下移动、首尾跳转、确认发送、`Esc` 取消、鼠标点击选择与双击发送、滚轮移动。选择器 MUST 显示每个会话的名称、目录与状态，并在发送中/发送结果时给出可见状态。选择器页标题 MUST 显示会话数量，header 右侧 MUST 显示当前仓库目录概要而 MUST NOT 显示 ref chips（该页与 ref 无关）；正文 MUST 直接以会话行开始，MUST NOT 以单独一行重复 `running Claude sessions` 标题；没有运行中的会话时在正文区域内居中显示无会话说明。确认后 MUST 保存导出副本到 `.git/diffwalk/comments.md`、向所选会话发送评论文本并给出成功或失败提示；当前范围没有评论时 MUST 给出无评论提示且不打开发送或发送。

#### Scenario: 打开并选择会话
- **WHEN** 当前范围存在评论，用户在 diff 页按 `Y`
- **THEN** 打开 Claude session 选择器并列出运行中会话；用户选中一个会话确认后该会话收到评论文本，界面显示成功提示

#### Scenario: 取消选择
- **WHEN** 选择器打开时用户按 `Esc`
- **THEN** 关闭选择器并返回打开前的页面，不发送消息

#### Scenario: 没有评论时发送
- **WHEN** 当前比较范围没有评论时用户按 `Y`
- **THEN** 系统提示没有可发送的评论，不打开选择器也不连接任何会话

#### Scenario: 会话选择器 header 与正文
- **WHEN** 会话选择器页面渲染
- **THEN** header 标题含会话数量，右侧显示当前仓库目录概要且无 ref chips；有会话时正文第一行即第一个会话行，无会话时无会话说明在正文区域内居中显示，不重复标题文字

### Requirement: 向运行中的会话投递评论
系统 SHALL 通过所选会话记录中的本地 Unix 域套接字、按行分隔的 JSON 协议投递评论：先发送 `{"type":"auth","token":"<令牌>"}`，再发送 `{"type":"user","message":{"role":"user","content":"<导出 Markdown 文本>"}}`。导出文本 MUST 包含当前范围每条 open 评论线程的全部消息与作者，并附带 `diffwalk comment reply/resolve --as <name>` CLI 用法提示，使接收方 agent 能在处理后通过 CLI 回复、解决或保持打开。投递 MUST 带有限超时且不阻塞界面；连接失败、认证失败、套接字不存在、协议字段缺失或发送错误时 MUST 显示可读的失败原因，且 MUST NOT 启动新进程、使用 `--resume`/`--continue` 恢复会话或把消息写入非目标会话。发送前 MUST 把同一份导出文本写入 `.git/diffwalk/comments.md`；发送失败时副本 MUST 保留。

#### Scenario: 成功发送
- **WHEN** 所选会话存活且套接字可用，用户确认发送
- **THEN** 套接字依次收到认证行与用户消息行，消息内容为完整导出 Markdown 文本（含线程消息、作者与 CLI 用法提示），界面提示已发送到该会话

#### Scenario: 会话已退出或套接字不可用
- **WHEN** 选择器打开后所选会话退出或套接字无法连接
- **THEN** 发送失败并显示原因，导出副本仍保留在 `.git/diffwalk/comments.md`，界面未崩溃

#### Scenario: 会话协议不兼容
- **WHEN** 会话记录缺少会话 ID、套接字路径或令牌文件
- **THEN** 该会话不可发送，确认时显示不兼容/不可用的原因，不尝试恢复或重启会话

#### Scenario: 超时
- **WHEN** 连接或写入在限定时间内未完成
- **THEN** 发送被视为失败并提示超时，界面恢复可操作状态
