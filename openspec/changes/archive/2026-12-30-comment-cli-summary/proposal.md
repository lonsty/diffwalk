# Proposal: comment CLI 增加 review 汇总子命令

## Why

agent 处理评审意见的常见流程是：先看清当前范围里各状态、各文件、各作者分布，再决定 resolve/reopen/export 哪些。现在要跑多次 `list --json`（或 `list --count --status ...` + `scopes`）再自己聚合。成熟评审 CLI（gh pr view --json、gitlab mr 等）提供一次调用返回汇总视图：范围元信息、状态计数（open/resolved/outdated）、以及按路径与作者的分布。新增 `diffwalk comment summary` 让 agent 用一次调用拿到全部计数，减少多次 git/SQLite 往返，且与 `list`/`export` 的三类型定义严格一致。

## What Changes

- `cmd/diffwalk/comment.go` 新增 `summary` 子命令：`diffwalk comment summary [--json] [--scope KEY] [--base REF] [--head REF] [--compare MODE]`。
  - 文本输出：`scope: <key>`、`total/open/resolved/outdated` 计数行（与 `comment.FormatCounts` 的三类型 identity `total = open + resolved + outdated` 一致；范围不可推导 outdated 时只报 `total/open/resolved` 并注明 `outdated unknown`），以及按路径排序的每路径计数行（`path  total N · open X · resolved Y · outdated Z`，与导出分组一致）。
  - `--json` 输出对象 `{repo, scope, base, head, compare, outdatedKnown, counts:{total,open,resolved,outdated}, paths:[{path,total,open,resolved,outdated}]}`，`paths` 按路径排序。
  - `--json` 与文本使用同一套计算；命令 MUST NOT 修改数据库（同 list/export）。
- 更新 `commentUsage`、`main.go` 顶层 usage 子命令列表与 README `Comment CLI` 段落。

## Assumptions

- 计数沿用 `comment.Counts`/`comment.FormatCounts` 类型；outdated 状态仅在从工作树推导范围（`known`）时计入，`--scope` 给出未知 outdated 时 `outdated` 为 0 且 `outdatedKnown: false`。
- 汇总不做 `--status`/`--path`/`--author` 过滤（它是范围整体视图；需要过滤用 `list --count`）。
