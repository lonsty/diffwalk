# Proposal: comment list 无结果时提示可用 --scope（复用 scopes 发现）

## Why

`diffwalk comment list --scope <不存在的键>` 或显式范围没有评论时只输出 `no comments`，用户/agent 不知道仓储里实际存了哪些范围键。`comment scopes` 已能列出，但 `list` 的成功路径没有把发现入口带出来；成熟 CLI（`gh`、`git`）在空结果时会提示如何列出可选值。

## What Changes

- `comment list` 文本模式（非 `--json`）在当前范围无评论（未用 `--status` 过滤）时，若当前数据库该仓储存有其他有评论的范围键，在 `no comments` 行后追加一行 `stored scopes: K1, K2, … · run diffwalk comment scopes`，最多显示前 3 个并用 `…` 省略，当前范围键自身不重复列出；若没有任何其他范围仍只输出 `no comments`。`--json` 输出保持 `[]` 契约不变。
- 更新 README Comment CLI 说明与 `comment-cli` 规范；测试覆盖空库、其他范围存在、当前范围有评论、`--json` 不变。

## Assumptions

- 使用现有 `db.ListScopes()`，不改变数据库；提示输出到标准输出，不改变退出码（仍为 0）。
