# Spec Delta

## ADDED Requirements

### Requirement: stats --by-dir 支持 --jsonl 输出

`diffwalk stats --by-dir --jsonl` SHALL 每行输出一个目录对象（`dir`/`files`/`added`/`deleted`/`lowAttention`），顺序遵循 `--sort`/`--reverse`/`--limit`/`--offset`；无目录时无输出并退出 0。`--jsonl` MUST 仅在 `--by-dir` 下可用（否则退出 2），并与 `--json` 互斥（退出 2）。

#### Scenario: 逐行目录对象

- **WHEN** 仓库有 3 个变更目录，用户运行 `diffwalk stats --by-dir --sort files --limit 1 --jsonl`
- **THEN** 输出恰好 1 行 JSON 对象，含 `dir`/`files`/`added`/`deleted`/`lowAttention`

#### Scenario: 非法组合

- **WHEN** 用户运行 `diffwalk stats --jsonl`（无 `--by-dir`）或 `diffwalk stats --by-dir --json --jsonl`
- **THEN** 均以退出码 2 失败并在 stderr 说明

### Requirement: stats --by-dir --sort 支持 avg 与 attention

`diffwalk stats --by-dir --sort` SHALL 额外接受 `avg`（每文件平均改动量 `(added+deleted)/files` 降序，files 为 0 时为 0，交叉相乘比较避免浮点误差，ties 按目录名升序）与 `attention`（非低关注文件数降序，ties 按目录名升序）；未知 `--sort` 的错误提示 MUST 列出全部取值 `path, files, added, deleted, low, avg, attention`。

#### Scenario: 按平均改动量排序

- **WHEN** 目录 a 有 1 个文件改动 10 行、目录 b 有 2 个文件共改动 10 行，用户运行 `diffwalk stats --by-dir --sort avg`
- **THEN** a 排在 b 之前；`--reverse` 翻转最终顺序

#### Scenario: 按 attention 文件数排序

- **WHEN** 两个目录文件数相同但低关注文件数不同，用户运行 `diffwalk stats --by-dir --sort attention`
- **THEN** 非低关注文件更多的目录排在前面，ties 按目录名升序

#### Scenario: 未知排序键

- **WHEN** 用户运行 `diffwalk stats --by-dir --sort bogus`
- **THEN** 退出码 2 且 stderr 列出 `path, files, added, deleted, low, avg, attention`
