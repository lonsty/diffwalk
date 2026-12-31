# Spec Delta

## ADDED Requirements

### Requirement: 评论总览排序键与 CLI 语义一致

评论总览页的排序键语义 MUST 与 CLI 一致：状态划分使用同一套三态（outdated 优先于 resolved，open 为未解决且未 outdated）；`replies` 按线程消息数降序；排序循环的往返与 `--sort`/`--reverse` 的平手规则对应（总览页平手回退 path 顺序，无 reverse 概念）。

#### Scenario: 三态判定一致
- **WHEN** 文件行已变更导致评论 outdated 但未 resolved，用户切到 open 排序
- **THEN** 该评论按 outdated 处理，不排在 open 组内，outdated 排序时排最前
