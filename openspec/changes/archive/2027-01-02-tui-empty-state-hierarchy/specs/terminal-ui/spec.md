# Spec Delta

## ADDED Requirements

### Requirement: 空状态层级与配色统一
系统 SHALL 以统一三层结构展示各页空状态块（标题、原因说明、动作行）：标题 SHALL 粗体并使用 `theme.Accent`（加载失败块保留 `theme.Deleted`），原因说明使用 `theme.Dim`，动作行按 ` · ` 分隔的每个 token 中真实键帽使用粗体 `theme.Body`（`type ...` 输入提示为弱化占位词，不作键帽）、说明使用 `theme.Faint`。普通页（文件树、仓库选择、Claude 会话、diff 空态/错误块）的空状态块 MUST 保持原有行数与居中布局；评论总览空态与无匹配可补齐为三行（标题、原因、动作），其新增原因与动作文案以本需求为准；其余既有纯文本与键位文案 MUST 保持不变。各行 MUST 按终端可见宽度裁剪且不得超过终端宽度；帮助页无匹配说明按宽度换行并保持 ` · ` 分隔；monochrome 主题 MUST 只使用粗体、不输出颜色 SGR。

#### Scenario: 各页空状态三层配色
- **WHEN** 文件树、仓库选择、Claude 会话、评论总览、diff 或帮助页显示空状态或无匹配说明
- **THEN** 首行为粗体强调色标题，第二行为暗色原因说明，动作行中的真实键帽为粗体主体色、说明为弱化色，`type ...` 占位词不作键帽

#### Scenario: 文案与键位不变
- **WHEN** 以纯文本（去除 ANSI）查看任一空状态块
- **THEN** 既有文案与键名（如 `u show all files`、`W show them`、`r retry`、`f switch whole file`、`esc clear filter`、`esc clear search · / edit search`）均保留；评论空态新增 `esc back` 动作行并只列出评论页实际绑定的键

#### Scenario: 窄终端与浅/深/单色主题
- **WHEN** 终端宽度为 2/10/20/40/100 或主题为 dark / light / mono
- **THEN** 空状态各行不超出终端宽度，普通页空状态块仍居中且行数不变；mono 主题不输出颜色转义序列
