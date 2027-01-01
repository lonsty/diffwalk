# Proposal: comment export --jsonl 逐条 JSONL 输出

## 目标

为 `diffwalk comment export` 增加 `--jsonl`：把选中的评论按导出顺序逐条输出为紧凑的 `cliComment` JSON 对象（每行一条），与 `--json` 对象中的 `comments` 数组元素一致（含 `outdated`/`outdatedUnknown`，按 `--include-resolved` 与状态过滤后的同一选择）。

## 背景

`comment list`、`summary`、`review` 与 `stats --by-dir` 都支持 `--jsonl` 供脚本/jq 流式消费；`comment export` 只有 Markdown/`--json`/`--diff`，消费导出结果时要先解析整个 JSON 包装对象。补上 `--jsonl` 后导出也能逐行管道处理。

## 范围

- `cmdExport`：新增 `--jsonl` 布尔标志；与 `--json`、`--diff`、`--out` 互斥（退出 2，错误文案说明）。过滤（`--status`/`--path`/`--author`/`--text`/`--since`/`--until`/`--include-resolved`/`--include-patch`/`--scope`）与 `--json` 完全一致；无选中评论时输出空（0 行）。
- 每行对象复用 `exportJSON` 的评论对象形状（与 `--json` 的 `comments[]` 逐字段一致，含 `patch` 当 `--include-patch`）。
- 与 `--diff` 的 `--jsonl` 互斥；`--jsonl` 与 `--out` 互斥（与 `--diff` 不同，`--jsonl` 只写 stdout）。
- completion 为 `export` 增加 `--jsonl`；usage 与 README 同步。

## 非目标

- 不改 `--json` 包装对象字段。
