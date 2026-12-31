# Proposal: mark add/remove --stdin 支持 JSONL {"path"} 行与 --unreviewed 批量

## Why

`mark add/remove --stdin` 目前只接受纯文本路径（每行一个，`--null` 分隔），而 `comment add/move/reply/edit/delete --stdin` 都使用 JSONL 对象行，脚本在两者间切换需要两套解析。另外 `mark list --jsonl` 输出 `markFileJSON` 对象（带 `reviewed` 标志），无法直接管道回 `mark add --stdin` 标记某类文件。本轮让 `mark add/remove --stdin` 同时接受 JSONL `{"path":"..."}` 行（保留既有纯文本行向后兼容），并增加 `--jsonl` 标志替代 `--null` 的分隔控制？不：保持输入格式由行内容自动识别（以 `{` 开头的行按严格 JSONL 对象解析）。

## What Changes

- `diffwalk mark add --stdin` 与 `mark remove --stdin`：在非 `--null` 模式下逐行读取（`--null` 保持 NUL 分隔纯文本路径）。每行 trim 后为空跳过；以 `{` 开头的行 MUST 解析为严格 JSON 对象：仅允许 `path` 以及 `mark list --jsonl` 已知字段 `status`/`added`/`deleted`/`lowAttention`/`reviewed`/`stale`/`stored`（以任意 JSON 类型接受并忽略，只取 `path`），未知字段、重复键、大小写变体、尾随内容或空 path 退出 2 并点名行号；其余行按纯文本路径处理（每行一个，保持既有行为）。因此 `mark list --jsonl | mark add --stdin` 可直接使用。
- `--dry-run` 与 `--json` 语义不变；`mark add --stdin` 的 JSONL 行 path 为空白/缺失退出 2；重复 path 去重（保持既有 dedupe 行为）。
- 文档：`markUsage`、README Mark CLI 段更新；测试：`cmd/diffwalk/mark_stdin_test.go` 增加 JSONL 行、混合行、管道 mark list --jsonl、错误行号与未知字段用例。

## Assumptions

- 非 `-` 开头的纯文本路径行为完全不变；以 `{` 开头的行若 JSON 非法直接报错而不是当作路径。
- `--null` 模式不解析 JSONL（NUL 分隔输入按纯文本路径）。
