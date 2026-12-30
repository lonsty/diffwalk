# Proposal: comment list --count 与 comment export 的 --format 选项（补充机器可读输出）

## Why

脚本/agent 常需要 `comment list` 的条数摘要（如判断是否有 open 评论）而不解析 JSON 全量文本，或需要按文件汇总的 JSON 结构；同时 `comment export` 当前只有 Markdown 一种输出，脚本若想拿到导出评论 id 列表需要再解析正文。成熟 CLI 提供 `--json`/计数变体。本变更给 `list` 增加 `--count`、给 `export` 增加 `--json`（输出 `{repo, scope, base, head, mode, comments, count, ids}` 或 threads 结构），保持默认文本/Markdown 契约不变。

## What Changes

- `diffwalk comment list --count`：输出选中评论数（文本 `<N> comment(s)`，与 `--json` 互斥退出码 2）；遵循 `--status`/`--path`/`--scope` 等过滤规则；不修改数据库。
- `diffwalk comment export --json`：输出结构化 JSON：`{repo, scope, base, head, compare, comments, ids, text}`，其中 `comments` 为过滤后的评论条目（含 id/path/old/new/quote/resolved/author/messages），`ids` 与 `count` 一致，`text` 与 Markdown 导出一致（`comment.Format` 结果）；`--out` 写入 JSON 文本而非 Markdown（原子写）。
- 更新 `commentUsage`、README、`comment-cli` 规范，测试覆盖文本/JSON 字段、count 与过滤组合、互斥标志、--out JSON 原子写、空结果。

## Assumptions

- `--count` 文本格式：`0 comments`/`1 comment`/`N comments`（与 `countNoun` 同规则）。
- JSON 结构中 `comments` 使用 `cliComment` 形状（已有字段），顶层 `compare` 用 `mode.String()`，`base`/`head` 用 `.Label()`。
