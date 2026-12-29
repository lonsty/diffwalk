# Spec Delta

## ADDED Requirements

### Requirement: 差异页空内容判定复用纯文本行

差异页渲染 SHALL 复用加载时预计算的纯文本行判定内容是否为空（无可见行或仅显示 `(no changes)` 时视为空），MUST NOT 在每帧渲染中重复对全部差异行剥除 ANSI 转义；结果 MUST 与逐帧剥除判定一致。

#### Scenario: 重复渲染不重复剥 ANSI
- **WHEN** 差异内容已加载并完成空内容判定后，界面在同一文件上多次渲染（滚动、光标移动、悬停）
- **THEN** 空内容判定直接使用缓存的纯文本行，渲染结果与逐帧剥除 ANSI 判定一致

#### Scenario: 仅含空行或无变化提示仍显示空态
- **WHEN** 差异行只有空白行或仅包含 `(no changes)`
- **THEN** 页面显示 `no changes in this file` 空态
