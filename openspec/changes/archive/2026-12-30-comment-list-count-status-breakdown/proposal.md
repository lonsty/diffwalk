# Proposal: comment list --count --json 与 --count 状态细分

## 背景

`comment list --count` 只打印一个总数（`N comments`），脚本要按状态拆分（多少 open、resolved、outdated）时只能再跑 `--status open --count` 等多次；并且 `--count` 与 `--json` 互斥，没有机器可读的计数形态。`comment summary` 能给计数但会连带按路径汇总（大范围输出冗长）。

## 目标

- `comment list --count --json`：输出固定五字段 JSON 对象 `{"total": N, "open": O, "resolved": R, "outdated": X, "outdatedKnown": bool}`，计数遵循当前过滤（`--status`/`--path`/`--author`/`--text`/`--since`/`--until`）与 `--limit`/`--offset` 分页后的条目集合（与 `--count` 的数字一致）；outdated 状态未知时（显式 `--scope`）`outdated` 为 0 且 `outdatedKnown` 为 false，按 `open`/`resolved` 计数。
- 既有无 `--json` 的 `--count` 文本输出保持不变；`--jsonl` 与 `--count` 仍然互斥（退出 2）。
- completion 对 `list` 补全 `--count` 与 `--json` 的共存关系不变（已有两者），无需改；usage/README 同步。
- `--count --sort` 的排序仍忽略（计数不受排序影响）。

## 非目标

- 不改 `comment summary`
- 不改 `--count` 文本单复数
