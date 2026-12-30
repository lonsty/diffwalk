# Proposal: comment list 与 summary 支持 --jsonl 流式输出

## Why

`diffwalk comment list --json` 与 `summary --json` 输出的是单个带缩进的 JSON 数组/对象，脚本用 `jq` 逐条处理、边读边消费（`... | jq -r`、流式 agent 读评论）时需要先把整个数组读进内存。成熟 CLI（`gh pr list --json` 之外的 `git log --format`、`rg --json`、GitHub Actions 的 NDJSON 工具输出）普遍支持 JSON Lines。给 `comment list` 与 `comment summary` 增加 `--jsonl` 提供每行一条记录的 NDJSON 输出。

## What Changes

- `cmd/diffwalk/comment.go`：`cmdList` 与 `cmdSummary` 增加 `--jsonl` 布尔 flag：
  - `list --jsonl`：每条匹配评论输出一行紧凑 JSON，对象形状与 `list --json` 数组元素完全相同（`cliComment`），顺序与 `--sort`/`--reverse` 一致；无匹配输出空（0 字节）。
  - `summary --jsonl`：第一行为总体 `{"kind":"total","counts":{...},"outdatedKnown":...,"scope":...}`？——保持简单：summary 的每路径计数每条一行 `{"path":"...","total":N,"open":..,"resolved":..,"outdated":..}`，顺序与 `summary --sort` 一致；无路径输出空。为不与 `--json` 结构混淆，不对总体单发一行（脚本用 `list --count` 或 `summary --json` 取总数）。
  - `--jsonl` 与 `--json`、`--count`（list）互斥，同给退出码 2 并报错。
- usage 文本（`commentUsage`）与 README Comment CLI 段落补充说明。
- 测试 `cmd/diffwalk/comment_test.go`：多评论/无评论/过滤/sort 顺序/字段与 `--json` 元素一致/互斥错误码；summary `--jsonl` 每行路径计数与 `--json` `paths` 顺序一致。

## Assumptions

- 用户不可达，自行决定：输出紧凑单行 JSON（无缩进），按行换行；字段名与既有 `--json` 保持一致。
