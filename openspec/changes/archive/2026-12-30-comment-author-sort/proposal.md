# Proposal: 按作者排序（comment list/summary 与概览 o 循环）

## 目标

增加按根消息作者排序，方便按人分诊评论：
- `diffwalk comment list --sort author`
- `diffwalk comment summary --sort author`
- TUI comments overview 的 `o`/`O` 排序循环增加 `author`
排序键按作者名不区分大小写升序（空白作者归为 `unknown`），并列按默认路径顺序（path → line → created → id / 路径升序）。

## 背景

`comment summary --by-author` 已经按作者聚合计数，但无法按作者分组查看明细顺序；`comment list` 与概览也没有作者维度的排序。成熟 review 工具（GitHub/GitLab 文件视图、Phabricator）支持按审阅者/作者排序。

## 范围

- `cliSortKeys` 与 `sortCommentEntriesBy` 增加 `author` 分支（`RootAuthor()`，trim 后转小写；空为 `unknown`），tie-break 用 `commentPathLess`。
- `cliSummarySortKeys` 与 `sortSummaryPaths` 增加 `author`：按该路径/目录/作者聚合行内根作者排序（多作者时用最小作者名排序，并列路径），`--by-author` 下即按作者名。
- 概览 `commentsSort` 增加 `author` 模式（`o`/`O` 循环末尾），`comments_page.go` 比较作者；keymap `Long` 文案与 README（`UPDATE_README=1`）同步。
- completion 的 `--sort(...)` 提示更新；usage/README 同步。
- 测试覆盖 list/summary/概览排序与 completion。

## 非目标

- 不改 `--by-author` 聚合语义；不改 `--author` 过滤。
