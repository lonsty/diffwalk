# Design

- `cmd/diffwalk/stats.go`：
  - `parseFlags` bool flags 加 `jsonl`；校验：`--jsonl` 与 `--json` 互斥（`diffwalk stats: --jsonl cannot be combined with --json`，退出 2）；`--jsonl` 需要 `--by-dir`（`diffwalk stats: --jsonl only applies with --by-dir`，退出 2），检查顺序放在 `--limit`/`--offset` 的 by-dir 检查附近。
  - `--jsonl` 输出：排序与分页后的 `*res.Dirs` 每行 encode 一个 `statsDirJSON`，无目录时不输出任何行，退出 0；overall 汇总不进 JSONL。
  - `statsSortKeys` 追加 `"avg"`、`"attention"`；`sortStatsDirs` 新增分支：
    - `avg`：比较 `(a.Added+a.Deleted)*b.Files` 与 `(b.Added+b.Deleted)*a.Files`（用 int64 乘法，files=0 时比值为 0），降序，ties by name；
    - `attention`：`a.Files - a.LowAttention` 降序，ties by name。
  - `--sort` 取值提示 `path|files|added|deleted|low|avg|attention`；`statsUsage` 说明新键与 `--jsonl`。
- `cmd/diffwalk/completion.go`：stats 三种 shell 的 `--sort` 固定取值列表加 `avg`、`attention`，选项列表加 `--jsonl`（bash/zsh/fish 的 stats 分支与 fish `__fish_prev_arg_in --sort` 行为）。
- `cmd/diffwalk/main.go`：`usageHead` 的 stats 行加 `[--jsonl]`。
- README：`diffwalk stats` 用法行与 `--by-dir`/`--sort`/`--jsonl` 说明同步。
- 测试：新增 `cmd/diffwalk/stats_dir_jsonl_test.go`，复用 `newStatsRepo` 仓库（root `.`、`pkg`、`sub` 三个目录）覆盖：
  - `--by-dir --jsonl` 输出三行对象且字段正确、顺序随 `--sort`/`--reverse`/`--offset`/`--limit` 变化；
  - 无 `--by-dir` 的 `--jsonl` 与 `--json --jsonl` 组合均退出 2；
  - `--sort avg` 与 `--sort attention`：以 `newStatsRepo` 的目录数据断言顺序与 ties 按名，`--reverse` 翻转；未知 `--sort` 错误列出 avg/attention；
  - completion 断言三 shell stats 选项含 `--jsonl` 与 `--sort` 提示含 `avg attention`。
