# Spec Delta

## ADDED Requirements

### Requirement: 评论概览 r 键重新加载并保留视图状态

评论概览页 SHALL 支持 `r` 键触发与树页相同的完整变更列表 reload（重读文件列表、评论、outdated 状态、quick picks 与基线），reload 进行中 footer 状态 MUST 显示 `reloading…`；reload 完成后 MUST 保留概览的文本过滤、状态过滤与排序，并把光标重定位到 reload 前选中的评论（按路径与 id；该行消失时钳制到新可见集合内）。过滤输入、删除确认、帮助浮层与评论编辑器打开时 `r` MUST NOT 触发 reload。

#### Scenario: r 重读外部写入并保留过滤排序光标
- **WHEN** 概览带文本过滤与 `o` 排序并选中某线程，外部 CLI 写入新回复或新评论后用户按 `r`
- **THEN** reload 后行反映外部写入，过滤、排序与选中线程（路径+id）保持，footer 显示过 `reloading…`

#### Scenario: r 在模态状态下不触发刷新
- **WHEN** 概览的过滤输入激活、删除确认已武装、帮助打开或内联编辑器打开时用户按 `r`
- **THEN** 不发出 reload（过滤输入时 `r` 作为字符进入查询）

### Requirement: 评论概览文本过滤匹配回复正文与回复作者

评论概览的 `/` 过滤 SHALL 在路径、根消息摘要与根作者之外，再匹配线程内任意消息（根与回复）的正文与作者，不区分大小写，多个词 AND 且每个词可命中任一字段（正文覆盖与 CLI `--text` 一致；作者覆盖任意消息作者）；空或空白查询 MUST 匹配全部行。

#### Scenario: 过滤命中回复正文
- **WHEN** 概览中线程 A 的根消息无 `retry`，其一条回复含 `retry later`，用户输入 `/ retry`
- **THEN** 线程 A 保留在可见行中

#### Scenario: 过滤命中回复作者
- **WHEN** 线程 B 的根作者为 ann，但其一条回复由 claude 发布，用户输入 `/ claude`
- **THEN** 线程 B 保留在可见行中
