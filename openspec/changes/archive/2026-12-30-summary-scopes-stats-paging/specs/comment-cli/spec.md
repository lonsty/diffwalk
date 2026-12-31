# Spec Delta

## ADDED Requirements

### Requirement: comment summary 与 comment scopes 支持 --limit/--offset 分页

`diffwalk comment summary` SHALL 接受 `--limit N`/`--offset N`，在过滤、汇总与排序后对路径行（`--by-dir` 时为目录行）分页，作用于文本、`--json` 与 `--jsonl`；计数保持全量，`--json` 显式回显 `limit`/`offset`（含 `0`）。`comment scopes` SHALL 接受两标志，在 `--empty` 与排序后分页（文本/`--json`），与 `--prune` 组合退出 2。两者非法值退出 2，越界页空且退出 0；对已有列表越界分页时文本输出 `no scopes on this page`（`--empty` 加 `empty `）。

#### Scenario: summary 分页不影响总计

- **WHEN** 当前范围有 3 个路径且有评论，用户运行 `diffwalk comment summary --json --limit 1`
- **THEN** `paths` 只有第 1 个路径且回显 `"limit": 1`，`total` 计数仍为全部评论数

#### Scenario: summary --by-dir 与 JSONL 分页

- **WHEN** 用户运行 `diffwalk comment summary --by-dir --limit 1 --jsonl` 与 `diffwalk comment summary --offset 99 --json`
- **THEN** JSONL 只输出第 1 个目录行；越界页 `--json` 的 `paths` 为 `[]`，退出码 0

#### Scenario: scopes 分页与 --prune 冲突

- **WHEN** 用户运行 `diffwalk comment scopes --sort comments --limit 2 --offset 1`、`diffwalk comment scopes --prune --limit 1` 或 `diffwalk comment scopes --offset 99`
- **THEN** 前者返回排序后的第 2、3 个范围；`--prune` 组合退出码 2 并在 stderr 说明；越界页文本输出 `no scopes on this page` 且退出码 0
