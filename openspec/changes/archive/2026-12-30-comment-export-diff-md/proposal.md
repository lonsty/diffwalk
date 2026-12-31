# Proposal: comment export --diff 以统一 diff 为底输出（类似 review）

## Why

`comment export` 目前只有 Markdown（及 `--json`）形式，脚本/审阅者若想看“评论 + 上下文代码行”的纯文本，只能依赖 `--include-patch`（固定最多 60 行 hunk）。GitHub/GitLab 与 `git diff` 风格都提供“在 diff 上内嵌评论”的视图；`comment review --markdown` 只给文件清单不给代码。本轮新增 `comment export --diff`：输出统一 diff 文本，并在每个被评论行后附加评论块（作者、状态、消息），无评论的 hunk 不重复。

## What Changes

- `diffwalk comment export --diff [--status ...] [--path ...] [--author ...] [--text ...] [--since ...] [--until ...] [--scope KEY]`：以当前范围（或 --scope 存储范围）的原始统一 diff 为正文，按文件/行号匹配锚点（new 优先，old 其次），在被评论的行后追加注释块：
  ```
  @@ -1,2 +1,2 @@
   one
  +TWO
  >> comment <id> [open] ann: body (2 messages)
  ```
  评论块前缀 `>> comment `，多行正文以 ` ↵ ` 连接；同一行多评论按创建顺序逐行输出；outdated/resolved 状态在方括号内（`[open (outdated)]`、`[resolved]`）但默认只输出 open（与无过滤的默认导出集一致；`--status`/`--include-resolved` 可放宽）。
- `--diff` 与 `--json`/`--include-patch`/`--out` 互斥（退出 2）；`--include-resolved` 在 `--diff` 下允许 resolved 评论进入输出；`--diff` 无法推导范围（显式 `--scope`）时退出 1 说明（与 `--include-patch` 相同 warn 语义？——改为：显式 `--scope` 下 `--diff` 仍输出无 diff 的纯评论块列表并退出 0？不：直接退出 1 并说明需要工作树范围，与 review 一致）。
- 文本顺序：文件按路径升序，hunk 按原顺序，评论块按创建顺序（path → line → created → id）。
- completion：`export` 补全加 `--diff`；usage/README/主 spec 同步。
- 测试：新增 `cmd/diffwalk/comment_export_diff_test.go` 覆盖 open/outdated/resolved 状态、多评论行、多行正文、过滤组合、与 `--json`/`--include-patch` 冲突、`--out` 写入、无评论文件仍输出 diff、显式 `--scope` 报错。

## Assumptions

- `--diff` 输出不含 hunk 之外的上下文扩展（保持 `git diff` 原样）。
- 锚点匹配与 TUI 一致：new 行号优先，deleted 行的 old 锚点匹配 `-` 行。
