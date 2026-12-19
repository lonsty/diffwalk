# Spec Delta

## MODIFIED Requirements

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
