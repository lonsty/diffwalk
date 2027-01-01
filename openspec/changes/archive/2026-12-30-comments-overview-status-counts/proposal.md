# Proposal: 评论概览标题显示状态分布（open/outdated/resolved）

## 目标

TUI comments overview 页标题在评论总数（及过滤时的 `N of M`）后追加状态分布摘要，例如 `3 comments · open 1 · outdated 1 · resolved 1`，让审阅者不切状态过滤器也能一眼看到当前范围的未解决/过时/已解决数量；过滤态下该分布按可见行计算（与 `N of M` 一致），状态过滤器激活时仍保留 `<state> only` 与 `N of M`。

## 背景

`comments overview` 的行渲染已按三类状态上色，但标题只有总数；CLI 的 `summary` 与 `list --count --json` 已有状态分解。补上 TUI 概览的分布后可快速判断还剩多少未解决。

## 范围

- `internal/ui/pagespec.go` 的 commentsPage.TitleSegs：在 detail 中追加 `open N · outdated N · resolved N`（用 `m.commentRowStatus` 三态分类，与 `--status` 过滤与 `commentRowStatus` 一致）；计数仅统计当前可见行（`m.commentsVisible()`）。
- 零计数同样显示（`open 0`）以便发现清零；总数与 `N of M` 文案不变。
- README comments overview 段落同步说明。

## 非目标

- 不改行渲染、排序、键位或 CLI。
