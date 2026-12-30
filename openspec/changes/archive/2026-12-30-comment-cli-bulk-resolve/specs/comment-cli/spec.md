# Spec Delta

## ADDED Requirements

### Requirement: comment resolve/reopen 多 ID 原子批量

`diffwalk comment resolve` 与 `reopen` SHALL 接受一个或多个评论 ID（多个位置参数或逗号分隔）并在单个数据库事务内全部更新；任一 ID 不存在时 MUST 回滚整批、以退出码 1 失败并在标准错误点名该 ID；显式 ID 模式下 `--scope`/`--base`/`--head`/`--compare` MUST 以退出码 2 拒绝；仍要求 `--as NAME`。

#### Scenario: 多 ID 批量解决
- **WHEN** 用户运行 `diffwalk comment resolve id1 id2 --as Claude`
- **THEN** 两个评论均 resolved by Claude，标准输出每个 id 一行，退出码 0

#### Scenario: 缺失 ID 整批回滚
- **WHEN** 用户运行 `diffwalk comment resolve id1 missing --as Claude`
- **THEN** 退出码 1，标准错误报告未找到，`id1` 保持原状态

### Requirement: comment resolve/reopen 的 --all 范围批量

`resolve --all` SHALL 解决范围内 open（未 resolved 且未 outdated）评论，`reopen --all` SHALL 重开范围内 resolved（resolved 且未 outdated）评论，outdated 评论 MUST 不参与；`--all` MUST 与显式 ID 互斥（退出码 2），与 `--scope`/`--base`/`--head`/`--compare` 组合，需要范围可推导（outdated 状态可知），显式 `--scope` 使 outdated 未知时 MUST 以退出码 1 失败；无匹配时输出 `no open comments` / `no resolved comments` 且不修改数据库（退出码 0）；`--json` SHALL 输出 `{action, scope, ids, count}`（显式 ID 模式在所有 ID 同属一个范围时给出该范围键，否则为空）。

#### Scenario: --all 批量处理 open 评论
- **WHEN** 范围内有 open 与 resolved 评论，用户运行 `diffwalk comment resolve --all --as Claude --json`
- **THEN** 仅 open 评论被解决，JSON 含 action/scope/ids/count，退出码 0；再次运行输出 `no open comments`

#### Scenario: --all 与显式 ID 互斥
- **WHEN** 用户同时传 id 与 `--all`
- **THEN** 命令以退出码 2 失败

#### Scenario: 显式范围缺少 outdated 状态
- **WHEN** 用户运行 `diffwalk comment resolve --all --scope master...other --as Claude`
- **THEN** 以退出码 1 失败并提示需要可从工作树推导的范围
