# Proposal: 文件列表排序键扩展与会话输出可解析性

## Why

`comment list`、`comment summary`、`comment review` 与 `mark list` 都已支持 `--sort`/`--reverse`，但覆盖不完整：

- `comment review` 与 `mark list --sort` 缺少 `low`（低关注文件优先）、`reviewed`/`unreviewed`（审阅状态优先）与 `comments`（评论数优先）排序键，审阅者无法把“未读且评论多”的文件排到最前；
- `comment list --sort` 缺少按消息数排序，脚本无法找出讨论最热的线程；
- `comment sessions` 文本行在 cwd 含空白时与空格分隔字段冲突，不可机器解析。

本轮统一扩展文件列表排序键（`mark list` 与 `comment review` 共用 `fileSortKeys`），并补 `comment list --sort replies` 与 `comment sessions` 含空白 cwd 的引号输出。

## What Changes

- `fileSortKeys` 扩展为 `path|size|added|deleted|status|low|reviewed|unreviewed|comments`：
  - `low`：low-attention 文件在前，并列按路径；
  - `reviewed`：已审阅文件在前；`unreviewed`：未审阅文件在前；并列按路径；
  - `comments`：评论数（open+resolved+outdated，经过滤）降序，并列按路径；
  - `mark list` 允许 `path|size|added|deleted|status|low|reviewed|unreviewed`；`--sort comments` 在 `mark list` 以退出码 2 拒绝（仅 `comment review` 支持）；
  - `comment review` 支持全部键。
- `comment list --sort` 新增 `replies`：按消息数（len(Messages)）降序，并列回退默认 path/line/created/id 顺序；与 text/json/jsonl/count 一致。
- `comment sessions` 文本行在 cwd 含空白字符时以 `strconv.Quote` 包裹 cwd；`--json` 不变。
- completion：`mark list` 与 `comment review` 的 `--sort` 值提示更新；`comment list` 的 `--sort` 加 `replies`。`commentUsage`/`markUsage`/README 同步。
- 测试：新增 `cmd/diffwalk/file_sort_triage_test.go`、`comment_list_replies_sort_test.go`、`comment_sessions_cwd_quote_test.go`；更新既有未知排序文案断言。

## Assumptions

- 新键平手按路径升序，`--reverse` 翻转最终顺序（含平手），与既有语义一致。
- `mark list --sort comments` 明确拒绝（退出 2）而非静默当作 path。
