# Proposal: comment summary 支持过滤标志并补齐 dry-run 文档

## Why

1. `diffwalk comment summary` 现在是范围整体视图，不接受 `--status`/`--path`/`--author`；agent 在“只看 Claude 的、某个目录下的待处理评论有多少”时仍得改用 `list --count`，而 `summary` 的按路径分布无法与过滤组合。与 `list`/`export` 使用同一套过滤语义（--status 三类型、--path 目录前缀、--author 根消息作者）能让 summary 成为“带过滤的视野汇总”，且默认无过滤时输出逐字节不变。
2. 前一变更 `comment-cli-bulk-dry-run` 在 README 的 `Comment CLI` 命令行块与 bullet 缺少 `--dry-run` 说明（实现与帮助文本已有，文档遗漏），本轮一并补齐并校对 usage/README。

## What Changes

- `cmd/diffwalk/comment.go` `cmdSummary`：
  - `parseFlagsMulti(... []string{"json"}, []string{"status", "path", "author"})`；校验与 `list` 一致：`--json` 为 bool；`--status=`/`--path=`/`--author=` 空值退出码 2；`cliStatusTypes` 非法状态退出码 2；`--status` 需要 outdated 可知（否则退出码 1，提示同 list）。
  - 计数前依次应用 `filterCommentsByAuthor`、`filterCommentsByPath` 与状态过滤（三类型分类，与 `list --status` 相同）；`counts`/`paths` 仅统计选中集合；无过滤时与原行为逐字节一致。
- README：`Comment CLI` 对应行（resolve/reopen 加 `[--dry-run]`）与 bullet 补齐 `--dry-run` 语义（文本将来时、缺失 ID 退出码 1、JSON `dryRun: true`、不修改数据库与范围 `updatedAt`）；summary 行与 bullet 补充过滤标志与空值/状态错误语义；`commentUsage` 同步 summary 用法。
- 不改变无过滤 summary 输出、其它子命令与存储。

## Assumptions

- summary 的过滤与 list 完全同构（先按 `--author`、`--path`，再按 `--status` 分类）；`--status` 在文档与错误提示中用与 list 相同的文案（前缀改为 `diffwalk comment summary:`）。
- `--status` 过滤为空时 summary 仍输出范围头、零计数与 `paths: []`（不输出 stored scopes 提示）。
