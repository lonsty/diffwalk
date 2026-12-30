# Spec Delta

## ADDED Requirements

### Requirement: comment delete 支持 --seq 删除单条回复消息
`diffwalk comment delete <id> --seq N --as NAME [--json]` SHALL 删除该评论线程中序号 N（N >= 2）的回复消息，同时保留根消息、其它回复、消息作者与时间、评论 id、锚点与 resolved 状态；删除后剩余消息保持原 seq 不重排，评论与范围的更新时间刷新。成功文本输出 MUST 为 `deleted <id> message N (<K> messages)`（K 为删除后剩余消息数）；`--json` MUST 输出与 `show --json` 同构的删除后评论对象。`--seq` 模式 MUST 与 `--all`、多个 ID、`--dry-run` 及过滤标志互斥（退出码 2），且 MUST 要求 `--as`；评论 id 不存在 MUST 以退出码 1 失败并点名该 id。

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
- **WHEN** 用户同时给出 `--seq 2` 与 `--all`、第二个 ID、`--dry-run` 或 `--path` 过滤
- **THEN** 以退出码 2 失败并说明互斥/仅适用于 `--all`

### Requirement: export 头部含删除消息提示行
`comment.Format` 范围头 MUST 在 `edit with:` 提示后包含 `delete with: diffwalk comment delete <id> --seq N --as Claude` 提示行，表明可删除指定序号的回复消息；其余提示行与正文格式保持不变。

#### Scenario: 导出头部带 delete 提示
- **WHEN** 用户运行 `diffwalk comment export` 或查看 `.git/diffwalk/comments.md`
- **THEN** 范围头含 `delete with: diffwalk comment delete <id> --seq N --as Claude` 行
