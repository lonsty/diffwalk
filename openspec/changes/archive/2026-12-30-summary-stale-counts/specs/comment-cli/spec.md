# Spec Delta

## ADDED Requirements

### Requirement: comment summary --stale 仅统计 outdated 评论
`diffwalk comment summary --stale` SHALL 仅把当前 scope 中 outdated 的评论计入计数，输出沿用现有
path/`--by-dir`（可与 `--depth N` 组合）/过滤/排序/`--reverse`/分页规则；`--stale` 与 `--by-author`
互斥（exit 2），在 outdated 状态未知（如显式 `--scope` 非派生）时 MUST 报错并以退出码 1 结束。
`--json` 在 stale 模式 MUST 输出 `"stale": true` 且 counts 只反映 outdated 评论。

#### Scenario: stale 模式计数与 --status outdated 一致
- **WHEN** 当前范围既有 open 也有 outdated 评论，运行 `diffwalk comment summary --stale --json`
- **THEN** 输出 `"stale": true`，`counts.total == counts.outdated`，每条 path 行的 open/resolved 为 0

#### Scenario: stale 与 by-author 互斥
- **WHEN** 运行 `diffwalk comment summary --stale --by-author`
- **THEN** 退出码 2 并在 stderr 说明互斥
