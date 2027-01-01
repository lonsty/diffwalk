# Spec Delta

## MODIFIED Requirements

### Requirement: comment delete 支持 --seq 删除单条回复消息

`diffwalk comment delete <id> --seq N --as NAME [--dry-run] [--json]` SHALL 删除该评论线程中序号 N（N >= 2）的回复消息，同时保留根消息、其它回复、消息作者与时间、评论 id、锚点与 resolved 状态；删除后剩余消息保持原 seq 不重排，评论与范围的更新时间刷新。成功文本输出 MUST 为 `deleted <id> message N (<K> messages)`（K 为删除后剩余消息数）；`--json` MUST 输出与 `show --json` 同构的删除后评论对象。`--seq` 模式 MUST 与 `--all`、多个 ID 及过滤标志互斥（退出码 2），且 MUST 要求 `--as`；评论 id 不存在 MUST 以退出码 1 失败并点名该 id，消息 seq 不存在 MUST 以退出码 2 失败。

#### Scenario: 删除中间回复
- **WHEN** 线程有根消息与两条回复，运行 `diffwalk comment delete <id> --seq 2 --as Claude`
- **THEN** 退出码 0，文本输出 `deleted <id> message 2 (2 messages)`，根消息与 seq 3 的回复保留，resolved 状态不变

#### Scenario: 删除最后一条回复
- **WHEN** 线程有根消息与一条回复，运行 `diffwalk comment delete <id> --seq 2 --as Claude --json`
- **THEN** 退出码 0，JSON 对象 `messages` 只剩根消息，`id`/`path`/`scope`/`resolved` 字段完整

#### Scenario: 非法与越界 seq
- **WHEN** 用户运行 `delete <id> --seq 1`、`--seq 0`、`--seq abc`、`--seq=` 或 `--seq 9`（线程只有 2 条消息）
- **THEN** 均以退出码 2 失败；`--seq 1` 提示不能删除根消息，越界时标准错误说明该评论没有该序号的消息及当前消息数

#### Scenario: seq 与批量模式互斥
- **WHEN** 用户同时给出 `--seq 2` 与 `--all`、第二个 ID 或 `--path` 过滤
- **THEN** 以退出码 2 失败并说明互斥/仅适用于 `--all`

### Requirement: comment delete --stdin 输入校验与标志冲突

`--stdin` 输入行 MUST 通过校验：id 必填；seq 若出现必须为 >=2 的整数（`null`、非整数、`<=1` 拒绝）；重复 `(id, seq)` 行拒绝；空输入退出 2。`--dry-run` 是与 `--stdin` 合法的组合（只读预览）；`--stdin` MUST 与位置 id、`--all`、`--seq` 及 `--status/--path/--author/--text/--scope/--base/--head/--compare/--since/--until` 互斥，缺少 `--as` 或违反互斥均以退出码 2 失败；存储错误（缺失 id、根消息删除、消息不存在）以退出码 1 失败。

#### Scenario: 非法输入
- **WHEN** 输入 `{"id":"c1","seq":1}`、`{"id":"c1","seq":null}`、重复 `{"id":"c1"}` 行或空输入
- **THEN** 均以退出码 2 失败并在 stderr 点名输入行或说明原因

#### Scenario: 冲突标志
- **WHEN** 用户运行 `diffwalk comment delete --stdin c1 --as Claude`、`--stdin --all --as Claude` 或 `--stdin --seq 2 --as Claude`
- **THEN** 均以退出码 2 失败并在 stderr 说明冲突

## ADDED Requirements

### Requirement: comment delete --seq 与 --stdin 支持 --dry-run 预览

`comment delete <id> --seq N` 与 `comment delete --stdin` SHALL 接受 `--dry-run`：执行与真实删除相同的全部校验（评论存在、消息 seq 存在、root 消息拒绝、重复行），以只读方式打开存储且不删除任何评论或消息。文本每条输出 `<id> message <N> would be deleted by <actor> (<count> messages)`（整线程行 `<id> would be deleted by <actor>`，批量按输入顺序，`count` 为该线程删除后剩余消息数，同线程多行删除按输入顺序累计）；`--json` 输出当前评论对象或按输入顺序的评论对象数组（整线程预览行的 outdatedUnknown 与真实删除一致为 true）。单条 `--seq` 缺失评论 MUST 以退出码 1 失败、消息 seq 不存在 MUST 以退出码 2 失败；批量任一缺失评论或消息 MUST 以退出码 1 失败并带 `line N:` 前缀；所有失败 MUST NOT 删除任何内容。

#### Scenario: 单条 --seq dry-run 不删除

- **WHEN** 用户运行 `diffwalk comment delete <id> --seq 2 --as Claude --dry-run`
- **THEN** 退出码 0，输出 `<id> message 2 would be deleted by Claude (<count> messages)`，线程消息不变

#### Scenario: 批量 --stdin dry-run 与校验

- **WHEN** 用户运行 `comment delete --stdin --dry-run --as Claude` 提交整线程行与消息行
- **THEN** 合法时按输入顺序输出预览行且不删除；缺失评论或 seq 时退出码 1 并带 `line N:`，任何内容都未删除
