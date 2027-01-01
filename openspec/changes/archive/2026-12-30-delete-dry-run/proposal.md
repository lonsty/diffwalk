# Proposal: comment delete --seq 与 --stdin 支持 --dry-run 预览

## 目标

`comment delete <id> --seq N` 与 `comment delete --stdin` 接受 `--dry-run`：执行与真实删除相同的全部校验（actor、评论存在、消息 seq 存在、root 消息拒绝、重复行），以只读方式打开存储且不删除任何评论/消息。

## 背景

`delete` 的线程模式与 `--all` 已有 dry-run；`--seq` 与 `--stdin` 仍直接拒绝 `--dry-run`（退出 2）。删除不可逆，补全预览后整个 `comment` 写入族（add/move/edit/reply/resolve/reopen/delete）在单条、`--all`、`--stdin` 上都有一致的 `--dry-run`。

## 范围

- `cmdDeleteMessage`（`delete <id> --seq N`）：`--dry-run` 只读打开，校验评论存在且消息 seq 存在（不存在报 `MessageNotFoundError` 文案退出 2，与真实一致），文本输出 `deleted <id> message <N> (<count> messages)` 的预览形式 `<id> message <N> would be deleted (<count> messages)`；`--json` 输出当前评论对象（outdated 与 `show --json` 一致）。
- `cmdDeleteBatch`（`delete --stdin`）：`--dry-run` 只读打开，逐行按真实 `DeleteMessages` 的同一顺序校验（缺失评论、seq 不存在，带 `line N:`），全部通过后不删除；文本逐行输出：整线程行 `<id> would be deleted`，消息行 `<id> message <N> would be deleted (<count> messages)`；`--json` 输出按输入顺序的当前评论对象数组。
- 去掉两处 `--dry-run` 拒绝分支；completion 已含 `--dry-run`；usage 与 README 同步。

## 非目标

- 不改变真实写入路径。
