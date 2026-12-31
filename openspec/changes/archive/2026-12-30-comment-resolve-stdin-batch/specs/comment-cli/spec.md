# Spec Delta

## ADDED Requirements

### Requirement: comment resolve/reopen --stdin 批量状态切换

`diffwalk comment resolve --stdin --as NAME [--json]` 与 `diffwalk comment reopen --stdin --as NAME [--json]` SHALL 从标准输入读取 JSONL 行（空行跳过）：`{"id":"..."}` 按子命令语义解决/重开该评论，`{"id":"...","resolve":true|false}` 由行级布尔覆盖（true=解决，false=重开）；按输入行序在单个事务内执行，任一失败 MUST 回滚整批且不修改任何状态。文本模式按行输出 `<id> resolved by <as>` 或 `<id> reopened by <as>`；`--json` 输出更新后的评论对象数组（与 reply/edit/delete 批一致）。

#### Scenario: 混合批量解决与重开
- **WHEN** 输入两行 `{"id":"c1","resolve":true}` 与 `{"id":"c2","resolve":false}`，用户运行 `diffwalk comment resolve --stdin --as Claude`
- **THEN** c1 被解决、c2 被重开；文本分别输出 `c1 resolved by Claude` 与 `c2 reopened by Claude`，退出码 0

#### Scenario: reopen --stdin 默认语义
- **WHEN** 输入 `{"id":"c1"}`，用户运行 `diffwalk comment reopen --stdin --as Claude`
- **THEN** c1 被重开；文本输出 `c1 reopened by Claude`，`--json` 对象 resolved 为 false

#### Scenario: 缺失 id 整批回滚
- **WHEN** 第一行合法、第二行 id 不存在
- **THEN** 退出码 1，stderr 点名输入行且含 `batch rolled back, nothing changed`，第一行目标状态未改变

### Requirement: comment resolve/reopen --stdin 输入校验与标志冲突

`--stdin` 输入行 MUST 通过校验：id 必填；`resolve` 字段若出现必须为布尔值（`null`、字符串、数字拒绝）；重复 id 行拒绝；未知字段拒绝；空输入退出 2。`--stdin` MUST 与位置 id、`--all`、`--dry-run` 及 `--path/--author/--text/--scope/--base/--head/--compare/--since/--until` 互斥；缺少 `--as` 或违反互斥均以退出码 2 失败。

#### Scenario: 非法输入
- **WHEN** 输入 `{"id":"c1","resolve":"yes"}`、`{"id":"c1","resolve":null}`、重复 `{"id":"c1"}` 行、`{"id":"c1","bogus":1}` 或空输入
- **THEN** 均以退出码 2 失败并在 stderr 点名输入行或说明原因

#### Scenario: 冲突标志
- **WHEN** 用户运行 `diffwalk comment resolve --stdin c1 --as Claude`、`--stdin --all --as Claude`、`--stdin --dry-run --as Claude` 或 `--stdin --path a.txt --as Claude`
- **THEN** 均以退出码 2 失败并在 stderr 说明冲突
