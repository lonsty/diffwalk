# Proposal: comment CLI 的 --sort 排序选项

## Why

`comment list` / `summary` 目前固定按“路径、行号、创建时间、id”排序，适合喂给 agent，但人用 CLI 排查“最近活跃的评论”“哪个文件的评论最多”时缺少排序手段；GitHub/GitLab 评论列表与 `git log --oneline` 等成熟工具都提供按最近更新排序或计数排序。一个正交的 `--sort`（list 另有 `--reverse`）成本低、语义清晰。

## What Changes

- `list` 新增 `--sort KEY`（`path` 默认、`line`、`created`、`updated`、`status`）与 `--reverse`：
  - `path` 保持现状（路径 → 行号 → 创建时间 → ID）；`line` 按行号；`created`/`updated` 按时间升序；
  - `status` 按 open < outdated < resolved 分组，同状态保持路径顺序；需要 outdated 状态已知（显式 `--scope` 时与 `--status` 一样报错，exit 1）；
  - `--sort` 值 trim 后大小写无关；未知值 exit 2 并列出可用值；`--sort=` 空值 exit 2；
  - `--reverse` 翻转最终顺序；文本与 `--json` 数组顺序一致；`--count` 只计数不排序。
- `summary` 新增 `--sort KEY`（`path` 默认、`total` 按计数降序、`updated` 按该路径过滤后评论的最近更新时间降序），同值按路径升序；不加 `--reverse`；未知/空值 exit 2。
- `export` 保持固定路径分组 Markdown 顺序，不支持排序选项。
- 排序实现共享 `sortCommentEntriesBy` / `sortSummaryPaths`；`commentUsage`、README `Comment CLI`、`openspec/specs/comment-cli/spec.md` 增补。
- 测试 `TestCommentCLIListSort`、`TestCommentCLISummarySort` 覆盖各 key、reverse、json/text 一致性、大小写无关、显式 scope 报错、summary 过滤后 updated、错误码。

## Assumptions

- `--sort` 与 `--reverse` 仅作用于展示顺序，不影响过滤集合与 `--count`/汇总计数；`export` 保持固定路径分组顺序。
- `status` 排序与三类型枚举一致：open < outdated < resolved。
