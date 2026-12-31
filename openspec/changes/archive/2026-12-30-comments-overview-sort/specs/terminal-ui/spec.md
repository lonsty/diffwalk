# Spec Delta

## ADDED Requirements

### Requirement: 评论总览页排序循环

评论总览页 MUST 提供 `o`/`O` 键（keymap 条目 `comments-sort`，`ctxComments`，帮助页 comments 段、--help 与 README 同步）在排序模式间循环：path（默认：path → 行号 → 创建时间 → id）/ status（open < outdated < resolved，再按 path → 行号 → 创建时间 → id）/ updated（UpdatedAt 降序，零时间视为最旧，再按 path/行号/创建时间/id），`O` 反向循环。排序模式 MUST 在跳转 diff 并返回后保留。切换排序后光标 MUST 仍定位到原先选中的评论（按 path 与 id 找回）；非默认排序时页脚在 `comments-filter` 之后显示 `o sort: <label>`，默认排序不显示；排序 MUST 只改变显示顺序，不影响状态过滤与 `/` 过滤的结果集合。非默认排序时页脚 MUST 显示 `o sort: <label>` 提示（默认排序不占用页脚宽度）。

#### Scenario: 循环与反向
- **WHEN** 总览页按 `o` 两次、再按 `O` 一次
- **THEN** 排序依次为 status、updated、status，页脚出现 `o sort: status`

#### Scenario: status 与 updated 顺序
- **WHEN** 有 open、resolved、outdated 三条评论，且 resolved 的更新时间最新
- **THEN** status 排序把 open 排在最前、outdated 次之、resolved 最后；updated 排序把最近更新的评论排在最前

#### Scenario: 光标与过滤保持
- **WHEN** 选中第二条评论后按 `o` 切换排序，且状态过滤为 open
- **THEN** 光标跟随原评论 id 移动，可见行集合不变
