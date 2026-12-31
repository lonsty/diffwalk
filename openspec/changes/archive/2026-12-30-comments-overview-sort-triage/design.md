# Design

- `commentsSort` 常量新增 `commentsSortUnresolved`、`commentsSortOpen`、`commentsSortOutdated`、`commentsSortReplies`；`commentsSorts` 顺序 `path, status, updated, unresolved, open, outdated, replies`；`label()` 返回小写名称。
- `commentRows()` 的 comparator 扩展：
  - `unresolved`：rank open/outdated=0, resolved=1；
  - `open`：open=0 其它=1；
  - `outdated`：outdated=0 其它=1；
  - `replies`：`len(a.c.Messages) > len(b.c.Messages)` 在前。
  以上比较后若相等回退 `commentRowPathLess`（含 `updated` 现有行为不变）。
- 所有状态判定复用 `m.commentRowStatus(row)`（outdated 优先于 resolved、open 当未解决）；与 commentsStateFilter 一致。
- keymap `comments-sort` Long 更新为 `"cycle comment sort: path / status / updated / unresolved / open / outdated / replies (O cycles backwards)"`，README 由 UPDATE_README=1 重新生成。
