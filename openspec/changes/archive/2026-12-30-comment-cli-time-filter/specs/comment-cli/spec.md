# Spec Delta

## ADDED Requirements

### Requirement: comment list/export/summary 支持 --since 与 --until

`diffwalk comment list`、`export`、`summary` SHALL 接受带值标志 `--since TIME` 与 `--until TIME`，只保留评论线程创建时间（根评论 `CreatedAt`）位于闭区间 `[since, until]` 内的评论；两个标志可单独或同时使用并与其他过滤标志（`--status`/`--path`/`--author`/`--text`）按 AND 组合；`--count`、`--json`、`--jsonl` 输出集合 MUST 与文本过滤一致；`--since` 晚于 `--until` MUST 返回空结果（`list` 输出 `no comments` 且不输出 stored scopes 提示，`--json` 为 `[]`）而非用法错误；过滤不掉任何评论时 MUST NOT 修改数据库。

#### Scenario: 只列出窗口内的评论
- **WHEN** 范围有三条创建时间分别为 1 小时前、2 小时前、3 天前的评论，用户运行 `diffwalk comment list --since 24h`
- **THEN** 只列出两条窗口内的评论，退出码 0

#### Scenario: 日期边界
- **WHEN** 用户运行 `diffwalk comment list --since 2026-01-01 --until 2026-01-01`
- **THEN** 保留创建时间在 2026-01-01 UTC 当天内的评论，`--until` 日期形式包含当天结束时刻

#### Scenario: 反向窗口
- **WHEN** 用户运行 `diffwalk comment list --since 2027-01-01 --until 2026-01-01`
- **THEN** 输出 `no comments`（`--json` 为 `[]`）退出码 0，不出现 stored scopes 提示

### Requirement: comment 批量写命令按时间过滤且显式 ID 拒绝时间标志

`diffwalk comment resolve --all`、`reopen --all`、`delete --all` SHALL 接受 `--since TIME` 与 `--until TIME`（与 `--status`/`--path`/`--author`/`--text` 按 AND 组合，仅作用于窗口内评论）；显式 ID 模式的 `resolve`/`reopen`/`delete` 与 `delete --seq` MUST 以退出码 2 拒绝 `--since`/`--until` 并说明仅用于 `--all`；`--dry-run` 预览集合与真实执行集合一致；无匹配时沿用原有空结果输出且不修改数据库。

#### Scenario: 批量解决仅窗口内评论
- **WHEN** 范围有一条 3 天前与一条 1 小时前的评论，用户运行 `diffwalk comment resolve --all --since 24h --as Claude`
- **THEN** 只解决 1 小时前的那条，另一条保持 open，退出码 0

#### Scenario: 显式 ID 拒绝时间标志
- **WHEN** 用户运行 `diffwalk comment resolve <id> --since 24h --as Claude` 或 `diffwalk comment delete <id> --seq 1 --until 24h --as Claude`
- **THEN** 以退出码 2 失败并说明 `--since`/`--until` 仅适用于 `--all`

### Requirement: 时间标志的取值格式与错误处理

`--since`/`--until` 取值 MUST 支持：带偏移的 RFC3339（如 `2026-12-30T08:00:00Z`）、UTC 日期 `YYYY-MM-DD`（`--since` 取当天 00:00:00 UTC，`--until` 取当天 23:59:59.999999999 UTC）、相对年龄 `30m`/`2h`/`7d`/`1w`（相对当前时刻往前，1d=24h、1w=7×24h）以及 `now`；零时刻 `0001-01-01T00:00:00Z` 与溢出的相对年龄 MUST 视为非法值；空值 MUST 以退出码 2 失败并说明需要值，其他无法解析的值 MUST 以退出码 2 失败并列出可接受格式；所有命令（`list`/`export`/`summary`/批量写）对非法值 MUST 以退出码 2 失败且不修改数据库。

#### Scenario: 相对年龄与零时刻
- **WHEN** 用户运行 `diffwalk comment list --since 30m` 与 `diffwalk comment list --until 0001-01-01T00:00:00Z`
- **THEN** 前者按当前时刻减 30 分钟过滤成功，后者退出码 2 并说明非法时间

#### Scenario: 非法值与空值
- **WHEN** 用户运行 `diffwalk comment list --since= "--until bogus"`
- **THEN** 空值以退出码 2 失败并说明 `--since` 需要值，非法时间格式以退出码 2 失败并说明可接受的时间格式
