# Spec Delta

## ADDED Requirements

### Requirement: stats --by-dir 支持 --limit/--offset 分页

`diffwalk stats --by-dir` SHALL 接受 `--limit N`（正整数）与 `--offset N`（非负整数），在 `--sort`/`--reverse` 后对目录表行分页，同时作用于文本表与 `--json` 的 `dirs` 数组；`files`/`added`/`deleted`/`attention`/`low` 汇总 MUST 保持全量，`--json` 显式给出时 MUST 回显 `limit`/`offset`（含 `--offset 0`）。不带 `--by-dir` 时 `--limit`/`--offset` MUST 以退出码 2 拒绝；非法值退出 2；越界页返回空目录行（文本仅表头）并退出 0。

#### Scenario: 排序后分页与全量汇总

- **WHEN** 仓库有 3 个变更目录，用户运行 `diffwalk stats --by-dir --sort files --limit 2 --offset 1 --json`
- **THEN** `dirs` 为按 files 降序排列后的第 2、3 个目录，`files.total` 仍为全部文件数，且 JSON 回显 `limit` 与 `offset`

#### Scenario: 非法值与参数冲突

- **WHEN** 用户运行 `diffwalk stats --limit 1`（无 `--by-dir`）、`diffwalk stats --by-dir --offset -1` 或 `diffwalk stats --by-dir --limit 0`
- **THEN** 均以退出码 2 失败并在 stderr 说明
