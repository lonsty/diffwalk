# Spec Delta

## ADDED Requirements

### Requirement: 查询输入历史回溯

所有查询/过滤类文本输入（树路径过滤、diff 搜索、ref 选择器搜索、仓库过滤、帮助搜索、Claude 会话过滤、评论概览过滤）SHALL 在 `Enter` 提交时记录非空的已提交查询到会话内历史（去重相邻重复，最多 50 条，最新在末尾，`Esc` 清空输入不删除历史）；输入激活时 `Up` MUST 回溯到更早的一条、`Down` 回到更新的一条，首次回溯前 MUST 暂存当前草稿，越过最新一条时 MUST 恢复草稿；回溯 MUST 将光标移到文本末尾并触发该输入原有的过滤/匹配刷新。用户编辑文本后，下一次 `Up` MUST 以当前文本为新草稿重新开始回溯。diff 行号输入（`:`）与非查询模态 MUST NOT 记录或回溯历史。

#### Scenario: diff 搜索回溯已提交查询
- **WHEN** 用户在 diff 页搜索 `foo` 并 Enter 提交，随后 Esc 清空并按 `/` 再按 `Up`
- **THEN** 搜索框恢复 `foo` 且匹配高亮与命中计数按 `foo` 重新计算

#### Scenario: 多次回溯与草稿恢复
- **WHEN** 用户先后提交 `foo` 与 `bar`，在新输入中按 `Up`、`Up`、`Down`、`Down`
- **THEN** 依次显示 `bar`、`foo`、`bar`、回到打开输入时的空草稿

#### Scenario: 编辑后重新开始回溯
- **WHEN** 用户回溯到 `bar` 后键入 `x`，再按 `Up`
- **THEN** 以 `barx` 作为新草稿，回溯到 `bar` 仍生效且再次 `Down` 恢复 `barx`

#### Scenario: 行号输入不记录历史
- **WHEN** 用户在 diff 页按 `:` 进入行号输入并按 `Up` 或提交数字
- **THEN** 输入不被历史替换，且历史中不记录数字
