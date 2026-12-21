## MODIFIED Requirements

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
