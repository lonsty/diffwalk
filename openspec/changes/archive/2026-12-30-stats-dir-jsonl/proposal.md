# Proposal: stats --by-dir 支持 --jsonl 流式输出与 --sort 扩展

## 背景

`diffwalk stats --by-dir` 目前只有文本表和 `--json`（整份对象含 `dirs`）两种输出。脚本要逐目录消费（`while read`、`jq -c` 流式处理）时只能解析单个大 JSON。`comment summary`/`mark list`/`comment review` 都已有 `--jsonl`，stats 缺一个对应的逐行流式形态；同时 `--sort` 目前只有 `path|files|added|deleted|low`，按"每文件平均改动量"（改动最重的目录）或 attention 文件数排序是常见需求。

## 目标

- `stats --by-dir --jsonl`：每行一个目录对象（`dir`/`files`/`added`/`deleted`/`lowAttention`），顺序同 `--sort`/`--reverse`/`--limit`/`--offset` 后的表；不带 `--by-dir` 时退出 2（`diffwalk stats: --jsonl only applies with --by-dir`）；与 `--json` 互斥（退出 2）。
- `stats --by-dir --sort` 扩展两个键：
  - `avg`：每个目录的平均改动量（`(added+deleted)/files`，交叉相乘比较避免浮点误差；files 为 0 视为 0），降序，ties by name；
  - `attention`：attention（非低关注）文件数降序，ties by name。
- 顶层 `usageHead`、`statsUsage`、completion（stats 的 `--jsonl` 和 `--sort` 取值提示）、README 同步。
- 原有 `--sort path|files|added|deleted|low`、`--limit`/`--offset`、`--json` 行为保持不变。

## 非目标

- 不按扩展名/作者分组
- 不改 `comment summary --by-dir`（后续可复用）
