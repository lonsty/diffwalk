# Spec Delta

## ADDED Requirements

### Requirement: mark list --limit/--offset 分页

`diffwalk mark list` SHALL 接受 `--limit N`（正整数）与 `--offset N`（非负整数），在 `--reviewed`/`--unreviewed`/`--low-attention` 过滤与 `--sort`/`--reverse` 排序之后对文件行分页：`--offset` 跳过前 N 行、`--limit` 最多保留 N 行。分页 MUST 同时作用于文本文件行、`--json` 的 `files` 数组与 `--jsonl` 行；`total`/`reviewed`/`unreviewed` 计数 MUST 保持过滤后的全量值；`--json` 在显式给出时附加 `limit`/`offset` 字段；越界页返回空 `files`（`[]`）、`--jsonl` 无输出、文本 `no files`，退出码 0。非法值退出 2；`--limit`/`--offset` 与 `--stale` 或 `--scope` 组合 MUST 以退出码 2 拒绝。

#### Scenario: 分页与排序
- **WHEN** 当前范围有 3 个变更文件，用户运行 `diffwalk mark list --sort size --limit 2 --offset 1`
- **THEN** 文本与 `--json` 的 `files` 返回按 size 排序后的第 2、3 个文件，`total` 仍为 3

#### Scenario: 越界页
- **WHEN** 用户运行 `diffwalk mark list --offset 99 --json` 与 `--jsonl`
- **THEN** JSON 的 `files` 为 `[]`、`--jsonl` 无输出、文本 `no files`，退出码 0

#### Scenario: 非法值与冲突
- **WHEN** 用户运行 `diffwalk mark list --limit 0`、`--offset -1` 或 `--stale --limit 1` 或 `--scope x --offset 1`
- **THEN** 均以退出码 2 失败并在 stderr 说明
