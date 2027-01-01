# Proposal: comment reply 与 edit（含 --stdin）支持 --dry-run 预览

## 目标

`comment reply <id>`、`comment reply --stdin`、`comment edit <id>` 与 `comment edit --stdin` 接受 `--dry-run`：执行与真实写入相同的全部校验（actor、评论存在、消息 seq 存在、空消息拒绝、--resolve/--reopen 互斥、重复行），以只读方式打开存储且不改动任何评论/消息。

## 背景

`comment` 写命令族中 add/move/resolve/reopen/delete 的单条、`--all` 与 `--stdin` 都已支持 `--dry-run`，只剩 `reply` 与 `edit` 缺失。补上后全部写入子命令都有一致的预览能力，脚本/助手批量回复与改写前可先确认目标与状态变化。

## 范围

- `cmdReply`：`--dry-run` 只读打开，校验评论存在；文本输出 `replied to <id> (message <N>, <status>)` 的预览形式 `<id> would reply (message <N>, <status>)`；`--json` 输出模拟后的评论对象（附加新消息、按 --resolve/--reopen 更新状态），outdated 与 `show --json` 一致。
- `cmdReplyBatch`：`--dry-run` 逐行校验存在并模拟追加（同 id 多行按 seq 递增），按输入顺序输出；文本每行 `<id> would reply (message <N>, <status>)`，`--json` 输出模拟后的评论对象数组。
- `cmdEdit`：`--dry-run` 只读打开，校验评论与 seq 存在；文本输出 `<id> would be edited (message <N>, <status>)`，`--json` 输出改写后的评论对象。
- `cmdEditBatch`：`--dry-run` 逐行校验并模拟改写，按输入顺序输出；文本 `<id> would be edited (message <N>, <status>)`，`--json` 输出数组。
- completion 为 reply/edit 增加 `--dry-run`；usage 与 README 同步。

## 非目标

- 不改变真实写入路径。
