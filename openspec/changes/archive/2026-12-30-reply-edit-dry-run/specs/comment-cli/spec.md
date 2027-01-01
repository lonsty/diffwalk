# Spec Delta

## ADDED Requirements

### Requirement: comment reply 与 edit 支持 --dry-run 预览

`comment reply <id>`、`comment reply --stdin`、`comment edit <id>` 与 `comment edit --stdin` SHALL 接受 `--dry-run`：执行与真实写入相同的全部校验（actor、评论存在、消息 seq 存在、空消息拒绝、`--resolve`/`--reopen` 互斥、重复行），以只读方式打开存储且不改动任何评论或消息。文本每条输出 `<id> would reply (message <N>, <status>)` 或 `<id> would be edited (message <N>, <status>)`（批量按输入顺序）；`--json` 输出模拟后的评论对象（单条）或按输入顺序的对象数组（批量），outdated 与 `show --json` 一致。失败 MUST 以与真实写入相同的退出码和 `line N:` 前缀报错且不做任何修改。

#### Scenario: reply dry-run 不写入

- **WHEN** 用户运行 `diffwalk comment reply <id> --as Claude --message ack --resolve --dry-run`
- **THEN** 退出码 0，输出 `<id> would reply (message <N>, resolved)`，线程消息与 resolved 状态不变

#### Scenario: edit dry-run 与校验

- **WHEN** 用户运行 `comment edit <id> --seq 2 --as Claude --message fixed --dry-run`
- **THEN** 退出码 0，输出 `<id> would be edited (message 2, open)`，消息正文不变；缺失消息 seq 时退出码 2 且不修改

#### Scenario: 批量 dry-run

- **WHEN** 用户运行 `reply --stdin --dry-run` 或 `edit --stdin --dry-run` 提交多行
- **THEN** 按输入顺序输出预览行且不写入；任一行缺失评论或 seq 时以退出码 1 失败并带 `line N:`
