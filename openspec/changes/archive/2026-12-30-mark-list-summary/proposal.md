# Proposal: mark list --count 与 mark list --sort reviewed/unreviewed 反向键

## 背景

`comment list` 有 `--count`/`--count --json`，而 `mark list` 只能整表输出；
脚本常只需"剩余未审文件数"（例如 CI 显示 `3 unreviewed files`）。另外 mark
list 的 `--sort reviewed` 把已审放前，缺少与 `unreviewed` 对称的过滤计数视图。

## 目标

- `diffwalk mark list --count [--json]`：文本输出 `<N> files`；`--json` 输出
  `{total,reviewed,unreviewed,lowAttention}`（过滤后、分页前的计数）。`--count`
  与 `--jsonl`、`--stale`、`--scope` 互斥（exit 2），可与 `--reviewed`/`--unreviewed`/
  `--low-attention`/`--sort`/filters/分页组合。
- `mark list --sort reviewed` 现在把已审放前；新增 `--sort unreviewed` 把未审放前
  （已有）。真正的缺口是 `--json` 缺 `lowAttention` 计数：在 `markListResult`
  增 `LowAttention int json:"lowAttention"` 并填充（含过滤后计数）。
- README mark CLI 与 usage、completion、测试 `cmd/diffwalk/mark_count_test.go`。

## 非目标

- 不改 mark list 文本行格式与 --json files 数组。
