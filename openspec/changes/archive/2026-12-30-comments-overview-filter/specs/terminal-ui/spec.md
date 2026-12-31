# Spec Delta

## ADDED Requirements

### Requirement: 评论总览页状态过滤循环

评论总览页 MUST 提供 `s`/`S` 键（keymap 条目 `comments-state-filter`，`ctxComments`，帮助页 comments 段、--help 与 README 同步）在评论状态过滤间循环：all / open / resolved / outdated / unresolved（`S` 反向循环）；`unresolved` MUST 匹配 open 与 outdated 两类（`comment review --check` 的待处理口径）；状态过滤 MUST 基于每行当前状态（outdated 优先于 resolved）并与 `/` 文本过滤同时生效（AND）；状态过滤 MUST NOT 修改任何评论或存储。状态过滤非 all 时标题 MUST 追加 ` · <label> only`，徽标 MUST 显示 `state: <label>`（与 `/` 过滤并存时以 ` · ` 连接）；无匹配时居中提示 MUST 标明当前状态条件。`Esc` MUST 先清 `/` 查询，再清状态过滤，再返回树页。

#### Scenario: 循环与反向
- **WHEN** 总览页按 `s` 一次、再按 `S` 一步
- **THEN** 状态过滤先从 all 变为 open，再回到 all，列表按状态收窄后恢复

#### Scenario: unresolved 口径与组合过滤
- **WHEN** 有 open、resolved、outdated 三条评论，按 `s` 到 unresolved
- **THEN** 仅显示 open 与 outdated 两条；再按 `/` 输入作者过滤时两者 AND 生效

#### Scenario: 视觉反馈与 Esc 层级
- **WHEN** 状态过滤为 outdated 且 `/` 查询为 `zzz`，用户按 `Esc` 两次
- **THEN** 标题含 `outdated only`、徽标含 `state: outdated`；第一次 `Esc` 清查询（保留状态过滤），第二次清状态过滤，仍在总览页
