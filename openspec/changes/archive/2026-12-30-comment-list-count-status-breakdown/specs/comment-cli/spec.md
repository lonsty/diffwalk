# Spec Delta

## MODIFIED Requirements

### Requirement: comment list 支持 --count 计数输出

`diffwalk comment list --count` SHALL 输出选中评论数量（`0 comments`/`1 comment`/`N comments`），遵循与 list 相同的过滤标志；与 `--json` 组合时 SHALL 改为输出状态计数对象（见下条）；`--count` 与 `--jsonl` MUST 互斥（退出码 2）；MUST NOT 输出评论行、stored scopes 提示或修改数据库。

#### Scenario: 计数输出
- **WHEN** 范围有 2 条 open 评论，用户运行 `diffwalk comment list --count` 与 `--count --path a.txt`
- **THEN** 分别输出 `2 comments` 与对应文件计数，退出码 0

#### Scenario: 互斥与过滤组合
- **WHEN** 用户运行 `diffwalk comment list --count --jsonl` 或 `--count --status open`
- **THEN** 前者退出码 2；后者输出 open 计数

## ADDED Requirements

### Requirement: comment list --count --json 状态计数

`diffwalk comment list --count --json` SHALL 输出一个 JSON 对象 `{total, open, resolved, outdated, outdatedKnown}`，统计当前过滤与 `--limit`/`--offset` 分页后的条目集合，并与无 `--json` 的 `--count` 总数一致；outdated 状态无法推导（显式 `--scope`，未从工作树推导）时 `outdated` 为 0 且 `outdatedKnown` 为 false（否则 true）。无 `--json` 的 `--count` 文本输出 MUST 保持不变；`--jsonl` 与 `--count` 组合 MUST 仍以退出码 2 拒绝。

#### Scenario: 状态细分计数

- **WHEN** 过滤后有 2 条 open、1 条 resolved、1 条 outdated 评论，用户运行 `diffwalk comment list --count --json`
- **THEN** 输出 `{"total":4,"open":2,"resolved":1,"outdated":1,"outdatedKnown":true}`

#### Scenario: 过滤与分页后的计数

- **WHEN** 用户运行 `diffwalk comment list --count --json --status open` 或 `--count --json --limit 1`
- **THEN** 计数只统计过滤/分页后的条目，且 `total` 等于同参数下文本 `--count` 的数字

#### Scenario: outdated 状态未知与互斥

- **WHEN** 范围不能推导 outdated 状态（显式 `--scope`，任意 key）时运行 `--count --json`，或运行 `--count --jsonl`
- **THEN** 前者 `outdatedKnown` 为 false 且 `outdated` 为 0；后者退出码 2 并在 stderr 说明
