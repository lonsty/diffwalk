# Proposal: CLI 只读命令的忽略空白视图对齐 TUI

## 目标

让只读 CLI 也能用与 TUI `w` 相同的“隐藏仅空白改动文件”视图，方便脚本与审阅流程只看到有实质改动的文件：

- `diffwalk stats` 支持 `--ignore-whitespace` / `--no-ignore-whitespace`，未显式给标志时按 `DIFFWALK_WHITESPACE` 环境变量默认（与 TUI 相同的取值 `ignore`/`1`/`true`，大小写与首尾空白不敏感）。
- `diffwalk mark list`（普通列表模式）支持同一对标志与环境默认。
- `diffwalk comment review` 支持同一对标志与环境默认。

两个标志互斥（同时给出退出码 2）；标志优先于环境变量。开启时文件列表用 `git diff -w` 语义隐藏仅空白改动的文件，摘要、分组、排序、分页、JSON/JSONL 与 Markdown 都基于过滤后的文件列表。

## 背景

TUI 已经用 `w` / `DIFFWALK_WHITESPACE` 隐藏仅空白改动文件（文件列表与 diff 都用 `git -w`），而只读 CLI（`stats`、`mark list`、`comment review`）仍固定使用完整变更集。成熟 diff 工具（`git diff -w --stat`、GitHub “Hide whitespace”）都允许在统计/列表视图里排除纯空白改动，便于审阅时只看实质变化。

## 范围

- 公共 helper `cliIgnoreWhitespace(pf)`：解析两个互斥布尔标志，未给时回退 `DIFFWALK_WHITESPACE`；`error` 用于互斥提示。
- `stats`：`statsChangedFiles` 把 ignoreWS 传给 `ListChangedOpts`；`statsResult` 仅在生效时带 `ignoreWhitespace: true`（omitempty）。
- `mark list`：`changedFilesForSpec` 增加 ignoreWS 参数；list 传入解析值，`mark add/remove/clear/prune` 与 `--stale`/`--scope` 不受环境变量影响；`--ignore-whitespace`/`--no-ignore-whitespace` 与 `--stale`/`--scope` 组合退出 2；`markListResult` 生效时带 `ignoreWhitespace: true`。
- `comment review`：`changedFilesForSpec` 传入解析值；文件行与 `comments`/`marks` 计数基于可见文件；outdated 推导仍按完整变更集（不因隐藏文件把评论翻成 outdated）；`--check` 仍把隐藏文件上未解决的评论算作 pending（与范围外文件评论一致）；`reviewResult` 与 `--jsonl` 头行生效时带 `ignoreWhitespace: true`。
- usage、README（配置表 `DIFFWALK_WHITESPACE` 行与 Stats / Mark CLI / Comment CLI 段落）、`completion`（bash/zsh/fish）同步。
- 测试覆盖：环境默认、标志覆盖环境、互斥退出 2、隐藏文件、JSON 字段、`mark list --stale/--scope` 拒绝、`review --check` 仍计数隐藏文件评论、completion。

## 非目标

- 不改 `--debug-diff`、`comment add/move`、`comment export --diff` 的 diff 锚点解析（锚点必须基于完整变更集）。
- 不改写命令（`comment reply/edit/resolve/delete`、`mark add/remove/clear/prune`）的行为。
- 不改 scope key / 指纹 / 评论与标记存储。
- 不改已有文本输出格式。
