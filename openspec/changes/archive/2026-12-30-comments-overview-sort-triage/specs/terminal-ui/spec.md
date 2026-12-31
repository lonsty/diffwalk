# Spec Delta

## ADDED Requirements

### Requirement: 评论总览排序循环扩展

评论总览页（`C`）的排序循环 `o`/`O` SHALL 依次为 `path -> status -> updated -> unresolved -> open -> outdated -> replies`（`O` 反向）。`unresolved` 把 open 与 outdated 排在 resolved 前；`open`/`outdated` 把对应状态的线程排在其它状态前；`replies` 把消息数更多的线程排在前；所有键平手 MUST 回退默认 path（path → line → created → id）顺序。切换排序 MUST 保持选中评论（按 id+path 跟随）且状态徽标/尾行显示 `sort: <label>`。

#### Scenario: 新排序键顺序
- **WHEN** 总览页含一个 resolved 线程、一个 open 线程与一个 3 消息的 open 线程，用户依次按 `o` 切到 unresolved / open / outdated / replies
- **THEN** unresolved 把两个非 resolved 线程排在 resolved 前，open 把 open 线程排前，outdated 把 outdated 排前，replies 把 3 消息线程排第一，平手仍按 path 顺序

#### Scenario: 反向循环与选中跟随
- **WHEN** 用户按 `O` 从 path 反向切换
- **THEN** 排序变为 replies，再按 `O` 依次为 outdated / open / unresolved / updated / status / path，选中评论保持在同一 id

#### Scenario: 与状态过滤组合
- **WHEN** 状态过滤设为 open 后切到 outdated 排序
- **THEN** 仅列出 open 线程（过滤生效）且排序标签显示 `sort: outdated`
