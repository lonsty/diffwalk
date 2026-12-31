# Proposal: comment summary / comment scopes / stats --by-dir 分页

## 背景

第 241 轮已为 `comment list`、`mark list`、`comment review` 加上共享的 `--limit`/`--offset` 分页，但其余按行输出的 CLI（`comment summary` 的路径/目录行、`comment scopes` 的范围列表、`stats --by-dir` 的目录表）仍只能整段输出。脚本要分页读取大量路径或范围时只能自己截断文本。

## 目标

- `comment summary` 支持 `--limit`/`--offset`：在过滤、汇总与排序后对 `paths`（或 `--by-dir` 时的 `dirs`）行分页；`total` 计数保持全量；文本、`--json`、`--jsonl` 同步分页；`--json` 显式给出时回显 `limit`/`offset`。
- `comment scopes` 支持 `--limit`/`--offset`：在 `--empty` 过滤与 `--sort`/`--reverse` 后对范围列表分页；文本与 `--json` 数组同步分页；与 `--prune` 组合退出 2。
- `stats --by-dir` 支持 `--limit`/`--offset`：对排序后的目录表行分页；总计与 attention/low 汇总保持全量；文本表与 `--json` 的 `dirs` 数组同步分页；`--json` 显式给出时回显 `limit`/`offset`；不带 `--by-dir` 时退出 2。
- 复用上一轮的 `parsePageFlags` 与 `pageRows`，错误文案前缀为各自子命令名。
- completion、usage 与 README 同步。

## 非目标

- 不改动已有 `comment list`/`mark list`/`comment review` 的分页行为
