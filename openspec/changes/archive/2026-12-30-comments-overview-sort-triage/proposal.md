# Proposal: 评论总览页排序循环新增 unresolved / open / outdated / replies

## Why

评论总览页（`C`）的 `o`/`O` 排序循环目前只有 `path / status / updated` 三种，无法把“未解决（open+outdated）”“仅 open”“仅 outdated”“讨论最多（消息数）”的线程排到最前；而 TUI 是审阅工作的主界面，审阅者常需要按待处理优先排序。本轮扩展现有循环并保持循环顺序可逆、选中项跟随。

## What Changes

- `commentsSort` 枚举与循环（`commentsSorts`）扩展为 `path -> status -> updated -> unresolved -> open -> outdated -> replies`；`o` 正向、`O` 反向循环。
- 新排序键语义（稳定、默认 path 序为平手回退）：
  - `unresolved`：open 与 outdated 排在 resolved 前；
  - `open`：状态为 open 的排在其它前；
  - `outdated`：状态为 outdated 的排在其它前；
  - `replies`：消息数（len(Messages)）降序。
- 状态徽标/尾行 `sort: <label>` 显示新 label（`unresolved`/`open`/`outdated`/`replies`）；keymap `comments-sort` 的 Long 更新为完整循环列表，README 重新生成。
- 测试：`internal/ui/comments_page_test.go` 增加各新键排序断言、O 反向循环、状态过滤+排序组合、选中项跟随；spec `review-comments` 与 `terminal-ui` 追加 requirement。

## Assumptions

- 新键平手沿用默认 `commentRowPathLess`（path → line → created → id），与 path 排序一致。
