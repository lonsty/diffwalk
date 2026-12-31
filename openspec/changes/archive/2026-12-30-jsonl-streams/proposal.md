# Proposal: mark list 与 comment review 的 --jsonl 流式输出

## Why

`comment list` 与 `comment summary` 已支持 `--jsonl`（每行一个紧凑 JSON 对象，便于 `jq -c` / `while read` 管道），但 `mark list` 与 `comment review` 只有整块 `--json`，脚本逐文件处理时需要先把整份 JSON 解析出来。成熟 CLI（`git log --format`、`gh ... --json`、`cargo --message-format=json`）在批量结果上提供逐行流。本轮为两个只读命令补齐 `--jsonl`，并沿用 `comment list` 的互斥与退出码约定。

## What Changes

- `diffwalk mark list --jsonl`：
  - 每个文件行一个紧凑 `markFileJSON` 对象（`path/status/added/deleted/lowAttention/reviewed`），顺序与 `--json` 的 `files` 一致（含 `--sort/--reverse` 与过滤）。
  - `--stale --jsonl`：每个失效路径一行 `{"path":..., "stale":true}`；`--scope KEY --jsonl`：每个存储路径一行 `{"path":..., "stored":true}`。
  - 无匹配时输出为空（不打印 `no files`）。`--jsonl` 不能与 `--json` 同用（退出 2）。
- `diffwalk comment review --jsonl`：
  - 首行 `{"type":"header", scope, base, head, compare, comments{total,open,resolved,outdated}, marks{files,reviewed,unreviewed,lowAttention}}`；
  - 每个变更文件一行 `{"type":"file", path, status, added, deleted, reviewed, lowAttention, comments{open,resolved,outdated}}`（与 `--json` 的 files 项同序）；
  - `--check` 时末行 `{"type":"check", ok, unreviewed, open, outdated}`，退出码语义与 `--check` 相同；不改变 `--check` 的退出码。
  - `--jsonl` 与 `--json`/`--markdown` 互斥（退出 2）。
- completion 表为 `mark list` 与 `comment review` 增加 `--jsonl`；README 与用法文本更新；spec delta 写入 `review-state` 与 `comment-cli`；新增测试覆盖逐行 JSON、顺序、互斥与无匹配。

## Assumptions

- JSONL 行均为单行紧凑 JSON（`json.Encoder` 默认，无缩进），字段名与对应 `--json` 保持一致。
- `--check` 的 pending 退出码在 `--jsonl` 下保持（先输出完整流，再返回退出码）。
