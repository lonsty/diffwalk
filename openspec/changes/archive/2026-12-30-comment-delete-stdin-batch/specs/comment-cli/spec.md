# Spec Delta

## ADDED Requirements

### Requirement: comment delete --stdin 批量删除

`diffwalk comment delete --stdin --as NAME [--json]` SHALL 从标准输入读取 JSONL 行（空行跳过）：`{"id":"..."}` 删除整个线程，`{"id":"...","seq":N}`（N>=2）仅删除第 N 条回复消息（保留根消息、其余消息与 resolved 状态）。所有行 MUST 按输入行序在单个事务内执行，任一失败 MUST 回滚整批。文本模式按行输出 `<id> deleted` 或 `deleted <id> message <seq> (<n> messages)`；`--json` 输出每次删除后的评论对象数组（与 reply/edit 批一致）。

#### Scenario: 混合批量删除
- **WHEN** 输入两行 `{"id":"c1"}` 与 `{"id":"c2","seq":2}`，用户运行 `diffwalk comment delete --stdin --as Claude`
- **THEN** c1 整个线程被删除、c2 仅第 2 条消息被删除；文本分别输出 `c1 deleted` 与 `deleted c2 message 2 (N messages)`，退出码 0

#### Scenario: 任一行失败整批回滚
- **WHEN** 第一行删除存在的 c1，第二行 id 不存在或 seq 不存在
- **THEN** 退出码 1，stderr 点名出错行且含 `batch rolled back, nothing deleted`，c1 仍存在

### Requirement: comment delete --stdin 输入校验与标志冲突

`--stdin` 输入行 MUST 通过校验：id 必填；seq 若出现必须为 >=2 的整数（`null`、非整数、`<=1` 拒绝）；重复 `(id, seq)` 行拒绝；空输入退出 2。`--stdin` MUST 与位置 id、`--all`、`--seq`、`--dry-run` 及 `--status/--path/--author/--text/--scope/--base/--head/--compare/--since/--until` 互斥，缺少 `--as` 或违反互斥均以退出码 2 失败；存储错误（缺失 id、根消息删除、消息不存在）以退出码 1 失败。

#### Scenario: 非法输入
- **WHEN** 输入 `{"id":"c1","seq":1}`、`{"id":"c1","seq":null}`、重复 `{"id":"c1"}` 行或空输入
- **THEN** 均以退出码 2 失败并在 stderr 点名输入行或说明原因

#### Scenario: 冲突标志
- **WHEN** 用户运行 `diffwalk comment delete --stdin c1 --as Claude`、`--stdin --all --as Claude`、`--stdin --seq 2 --as Claude` 或 `--stdin --dry-run --as Claude`
- **THEN** 均以退出码 2 失败并在 stderr 说明冲突
