# Proposal: stats --by-dir 支持 --depth 与 --sort low

## Why

`diffwalk stats --by-dir` 只按路径第一段分组，仓库有大目录（`internal/ui`、`cmd/diffwalk`）时全被压进一个 `internal` 行，看不出子目录的分布；成熟统计工具（`git diff --dirstat`、`tokei`、`cloc`）都允许控制分组深度。另外 `--sort` 只有 path/files/added/deleted，无法按低关注文件数排序（例如找出低关注噪声最多的目录）。本轮给 `stats` 增加 `--depth N`（`--by-dir` 的分组深度，默认 1）与 `--sort low`。

## What Changes

- `diffwalk stats --by-dir --depth N`：`N` 为正整数，按路径前 N 段分组（不足 N 段的文件归到其实际父目录，根文件仍为 `.`）；目录名用 `/` 连接（如 `internal/ui`）。`--depth` 不带 `--by-dir`、未知/非正数/非整数取值一律退出 2；默认 1 保持现有按第一段分组行为。JSON `dirs` 的 `dir` 字段同样输出深度目录名，`--sort`/`--reverse` 对深度分组同样生效。
- `diffwalk stats --by-dir --sort low`：按低关注文件数 `lowAttention` 降序（并列按目录名升序），`--reverse` 翻转；加入 `--sort` 接受值列表与 completion 值补全。
- `statsUsage`、`usageHead`（不变）、completion（bash/zsh/fish 的 --depth 值、--sort 值加 low、--depth 标志）、README Stats 段更新。
- `cmd/diffwalk/stats.go`：新增 `parseStatsDepth`、`statsDirKeyDepth(path, depth)`，`buildStatsResult` 接收 depth 参数；`statsSortKeys` 增加 `low`；`sortStatsDirs` 增加 `low` 分支。
- 测试：`stats_test.go` 增加深度分组（2/3 层、根文件、超浅文件）、非法 `--depth`、无 `--by-dir` 的 `--depth`、`--sort low` 与 `--reverse` 的文本/JSON 顺序、完成脚本包含 `--depth`/`low`。

## Assumptions

- `--depth` 上限不做硬限制（超出文件路径深度时等同于按完整路径分组）。
- 深度分组只改变 `--by-dir` 行键，不改动总览计数与 low/attention 划分。
