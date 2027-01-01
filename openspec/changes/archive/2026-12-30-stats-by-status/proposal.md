# Proposal: stats --by-status 按文件状态分组汇总

## 目标

为 `diffwalk stats` 增加 `--by-status`：把当前变更集按 git 文件状态（A/M/D/R/?，取列表里显示的字母分类；复制与类型变更由解析器归一为 A/M）汇总为每个状态的 files/added/deleted/lowAttention 行，与 `--by-dir` 的表格式、`--sort`、`--reverse`、`--limit/--offset`、`--json`/`--jsonl` 输出形态保持对称。

## 背景

`stats` 已有总计与 `--by-dir [--depth N]` 目录维度，但评审常见的问题是「改动里新增/删除/重命名各占多少」。补 `--by-status` 后可直接按状态看规模与分布，并与目录维度共享同一套排序/分页/JSONL 约定。

## 范围

- `stats` 新标志 `--by-status`：与 `--by-dir` 互斥（退出 2，`--by-dir cannot be combined with --by-status`）；`--depth` 需要 `--by-dir` 不变；`--sort`/`--reverse`/`--limit`/`--offset`/`--jsonl` 同样适用于 `--by-status`（`--jsonl` 要求 `--by-dir` 或 `--by-status` 之一）。
- 状态分组 key：按文件状态的显示类别字母（`A`/`M`/`D`/`R`/`?`，与变更列表展示一致），默认按文件列表的状态顺序 A/D/M/R/? 排序；排序键 `files/added/deleted/low/avg/attention` 与 `--by-dir` 相同规则（`path` 变为按状态名排序）。
- 输出：文本在总计块后追加 `status  files  added  deleted  low` 表（复用目录表对齐规则）；`--json` 增加 `statuses` 数组（字段 `status/files/added/deleted/lowAttention`）并回显 `byStatus`；`--jsonl` 每行输出一个状态对象。
- completion 为 stats 增加 `--by-status`；usage 与 README 同步。

## 非目标

- 不改 `--by-dir` 行为与现有 JSON 字段。
