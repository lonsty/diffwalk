# Proposal: diffwalk stats 支持 --by-file 文件明细表

## 背景

`stats --by-dir` / `--by-status` 汇总目录与状态，但审阅者常想按文件粒度看改动量最大的
文件（大重构里哪些文件行数最多、哪些低关注文件占篇幅），现在只能 `--json` 后自己排序。
与 `--by-dir`/`--by-status` 同构的 `--by-file` 明细表可直接复用排序、分页、JSONL 机制。

## 目标

- `diffwalk stats --by-file`：追加以文件为行的表（列 `path status added deleted low`），
  与 `--by-dir`、`--by-status` 三者互斥（exit 2）；默认按 path 升序。
- `--sort` 增加 `status`（状态字母升序）在 --by-status/--by-file 下有效；行排序复用
  files/added/deleted/low/path/status；`--reverse`、`--limit/--offset` 分页、`--jsonl`
  行输出、`--json` 的 `byFile: true` + `fileRows` 数组与 `--path` 过滤全部生效。
- `--jsonl` 行形如 `{path,status,added,deleted,lowAttention}`（与 mark list --jsonl
  同名同义）；`--json` 摘要里 files 数组只在 --by-file 出现。
- 文本表列宽按终端显示宽度对齐（复用 writeStatsTable 的列宽逻辑，6 列：path 左对齐，
  其余右对齐）。
- README/usage/completion（stats --by-file、--sort 加 status）、cli-stats + cli-completion
  spec delta、新增 `cmd/diffwalk/stats_by_file_test.go`。

## 非目标

- 不改 --by-dir/--by-status 的行为与默认排序；不增加新数据源。
