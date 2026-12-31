# Spec Delta

## ADDED Requirements

### Requirement: 评论概览导出与发送遵循过滤条件

评论概览页存在生效的文本过滤或状态过滤时，`y` 导出的 Markdown（剪贴板与 `.git/diffwalk/comments.md`）与 `Y` 发送到 Claude 会话的文本 MUST 只包含当前可见行的评论（`commentsVisible()` 的集合），状态过滤包含 resolved 时导出 MUST 渲染这些线程；无过滤时导出/发送行为与字节保持不变。可见集合为空时 `y` MUST NOT 写剪贴板/文件并提示 `no visible comments to export`，`Y` MUST NOT 打开会话选择器并提示 `no visible comments to send`；过滤生效时导出提示 MUST 带 `(filtered)` 后缀。

#### Scenario: 文本过滤缩小导出集合

- **WHEN** 概览页输入查询只匹配一条评论后按 `y`
- **THEN** 剪贴板与 `.git/diffwalk/comments.md` 只含该评论，状态栏提示带 `(filtered)`

#### Scenario: 状态过滤含 resolved

- **WHEN** 概览页 `s` 切到 resolved 后按 `y`
- **THEN** 导出包含可见的 resolved 线程正文

#### Scenario: 无可见评论

- **WHEN** 过滤后没有可见行时按 `y` 或 `Y`
- **THEN** 不写剪贴板/不打开会话选择器，分别提示 `no visible comments to export` / `no visible comments to send`
