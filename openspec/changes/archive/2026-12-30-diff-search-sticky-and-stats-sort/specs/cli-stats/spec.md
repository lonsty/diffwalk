# Spec Delta

## ADDED Requirements

### Requirement: diffwalk stats 目录排序

`diffwalk stats --by-dir` SHALL 支持 `--sort path|files|added|deleted`（默认 `path`：目录名升序；`files`/`added`/`deleted` 按对应计数降序，并列按目录名升序）与 `--reverse`（翻转最终顺序）；排序 MUST 同时作用于文本表格与 `--json` 的 `dirs` 数组；未知 `--sort` 值 MUST 以退出码 2 失败；未给 `--by-dir` 时 `--sort`/`--reverse` 合法但不产生可见变化。

#### Scenario: 按改动量排序
- **WHEN** 运行 `diffwalk stats --by-dir --sort added`
- **THEN** 目录表按 added 降序排列，并列目录按名称升序

#### Scenario: reverse 与 JSON 一致
- **WHEN** 运行 `diffwalk stats --by-dir --sort files --reverse --json`
- **THEN** `dirs` 数组顺序为 files 升序、并列目录名降序，与文本表格一致

#### Scenario: 未知排序值
- **WHEN** 运行 `diffwalk stats --sort bogus`
- **THEN** stderr 报错并以退出码 2 失败
