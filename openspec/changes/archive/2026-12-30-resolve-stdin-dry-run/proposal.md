# Proposal: resolve/reopen --stdin 支持 --dry-run 预览

## 目标

`diffwalk comment resolve --stdin` 与 `diffwalk comment reopen --stdin` 接受 `--dry-run`：逐行解析校验（id、resolve 布尔、重复 id、缺失 id），以只读方式打开存储，不修改任何评论。

## 背景

单条 `resolve <id>`、`resolve --all` 与 `delete`/`move`/`add` 的 `--stdin` 都已有 dry-run；只有 `resolve/reopen --stdin` 仍直接拒绝 `--dry-run`（退出 2）。补上后批量解决/重开脚本可先预演。

## 范围

- `cmdResolveBatch`：`--dry-run` 时只读打开存储，逐行查评论并验证全部 id 存在（任一缺失整批失败，退出 1 并带 `line N:`）；不调用 `SetResolvedEach`；文本每行输出 `<id> would be resolved|would be reopened by <actor>`（与单条 dry-run 的 `bulkVerb` 一致）；`--json` 输出 `cliComment` 数组（同正常模式）。
- 去掉 `--stdin does not support --dry-run` 拒绝分支。
- completion 已含 resolve/reopen 的 `--dry-run`，无需改动；usage 与 README 同步。

## 非目标

- 不改变真实写入路径。
