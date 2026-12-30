# Proposal: comment CLI 增加 scopes 子命令列出仓储的已存评论范围

## Why

`diffwalk comment list/export/show` 的 `--scope KEY` 需要精确的范围键（如 `master...feature/x`、`3dot:abc..def`），但 CLI 目前没有任何命令可以发现仓储里存了哪些范围键及其更新时间、评论数量；`store.ListScopes` 只在 `--scope` 查模式时内部使用。成熟 CLI（`gh pr list`、`git branch -v`）都会提供列出入参的入口，便于 agent 和脚本发现 `--scope` 的合法值。

## What Changes

- 新增 `diffwalk comment scopes [--json]`：列出当前仓储在全局数据库中存过的所有评论范围（按最近更新时间降序），文本模式每行输出范围键、种类、比较模式、基线短哈希、评论数和更新时间；`--json` 输出结构化数组（含完整基线提交）。空仓储文本输出 `no stored scopes`、JSON 输出 `[]`。只读、不修改数据库。
- 更新 `commentUsage`、顶层 `--help` 行、README Comment CLI 用法与说明、`comment-cli` 规范。

## Assumptions

- 复用现有 `store.ListScopes()`，不新增数据库查询或 schema 变更。
- 文本输出信息充分便于人工阅读，脚本解析使用 `--json`。
