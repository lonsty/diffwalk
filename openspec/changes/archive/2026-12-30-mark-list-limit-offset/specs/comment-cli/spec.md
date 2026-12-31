# Spec Delta

## ADDED Requirements

### Requirement: comment review --limit/--offset 文件行分页

`diffwalk comment review` SHALL 接受 `--limit N`（正整数）与 `--offset N`（非负整数），在过滤与 `--sort`/`--reverse` 之后对文件行分页，作用于文本、`--json` `files`、`--jsonl` 文件行与 `--markdown` `## Files`（`## Comments` 不截断）。`marks`/`comments` 计数与 `--check` 结果保持全量；`--json` 与 `--jsonl` header 显式回显 `limit`/`offset`（含 `0`）；越界页空、非法值退出 2。

#### Scenario: 分页不影响计数
- **WHEN** 当前范围 3 个文件，用户运行 `diffwalk comment review --limit 1 --json`
- **THEN** `files` 只有第 1 个文件且 `limit` 为 1，而 `marks.files` 仍为 3、`check` 计数不变

#### Scenario: markdown 清单分页
- **WHEN** 用户运行 `diffwalk comment review --markdown --limit 1`
- **THEN** `## Files` 只列 1 个文件，`## Comments` 仍包含全部评论

#### Scenario: 非法值
- **WHEN** 用户运行 `diffwalk comment review --limit 0` 或 `--offset -1`
- **THEN** 退出码 2 并在 stderr 说明
