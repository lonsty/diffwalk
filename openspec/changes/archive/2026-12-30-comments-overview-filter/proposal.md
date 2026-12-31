# Proposal: 评论总览页增加状态过滤切换

## Why

评论总览页（`C`）目前只能按路径/文本/作者做子串过滤（`/`），当范围里有几十条评论、open 与 resolved/outdated 混杂时，评审者常常只想看"还没解决的"或"已过期的"。diff 页、树页都已有"循环状态筛选"的键位（树页 `u`/`U`），但总览页没有对应的状态维度。成熟审阅工具（GitHub PR review threads 的 Resolved/Outdated 过滤、Gerrit 的 unresolved 过滤）都提供状态筛选。本轮为评论总览页新增状态过滤循环键 `s`/`S`（all / open / resolved / outdated / unresolved），与 `/` 子串过滤叠加生效，并在标题、徽标、页脚与无匹配提示中体现，键位进入 keymap 单一来源（帮助页、--help、README 同步）。

## What Changes

- 评论总览页新增无状态过滤 `commentsFilter`（all / open / resolved / outdated / unresolved）与键位 `s`/`S`（正向/反向循环）：
  - `unresolved` 表示"未解决"（open + outdated，即 `comment review --check` 口径的待处理集合）；
  - 状态过滤与 `/` 过滤 MUST 同时生效（AND）；状态过滤 MUST NOT 修改任何评论状态或存储；
  - 标题在状态过滤非 all 时追加 ` · <label> only`（与树页 `revFilter` 标题口径一致）；页脚徽标依次显示 `filter <q>` 与 `state: <label>`（两者同时存在时并列，均存在时用 ` · ` 分隔）；
  - 无匹配时居中提示文案为 `no comments match`（带查询/状态条件时附当前条件摘要，`Esc` 仍先清 `/` 查询再清状态过滤再返回）；
  - `U` 已有旧过滤含义？——总览页当前无 `U` 绑定，`S` 与 `s` 对称。
- 键位单一来源 `keymap.go` 新增 `comments-state-filter`（`s`/`S`，`ctxComments`，帮助页 `comments` 段与 README 评论总览矩阵、`--help` 同步）；README 评论总览小节与 README keymap 块更新（`UPDATE_README=1` 生成）。
- 测试：`comments_page_test.go` 覆盖状态循环、与子串过滤叠加、徽标/标题/无匹配文案、Esc 层级清空、鼠标/跳转不受影响；spec delta 写入 `terminal-ui`。

## Assumptions

- 状态过滤的过滤基于行当前状态（`commentRowStatus`，outdated 优先于 resolved），与树页 review filter 的状态口径一致。
- `Esc` 在同时存在子串与状态条件时先清子串（与现有顺序一致），再按一次清状态，再按一次返回树页。
