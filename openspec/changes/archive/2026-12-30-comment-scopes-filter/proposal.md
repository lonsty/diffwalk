# Proposal: comment scopes --match 过滤与 --json 时间字段

## 背景

`diffwalk comment scopes` 列出所有 scope 行，但没有按关键字筛选（scope key、
kind、mode），`--json` 行也没有最后更新时间字段，脚本做 stale 检测时需要猜。
而 `comment sessions --match` 已有子串匹配先例。

## 目标

- `comment scopes --match QUERY`（可重复，逗号切分与 `--match` 先例一致？采用
  空格分词 AND 规则，与 TUI 查询一致：每个 term 对 key/kind/mode 做大小写不敏感
  子串匹配）：只保留全部 term 命中的 scope；与 `--empty`、`--sort`、`--reverse`、
  分页、`--json`/`--jsonl` 均可组合；`--prune` 时 `--match` 限定可删范围
  （仅匹配的 scope 参与 prune，dry-run 同样）。
- `comment scopes --json`/`--jsonl` 行新增 `updatedAt`（RFC3339，空值省略）与
  `comments`（已存在的 Comments 字段？需检查 cliScope 结构）——仅补 `updatedAt`
  omitempty。
- README comment CLI、usage、completion（scopes 加 `--match`）、测试
  `cmd/diffwalk/comment_scopes_match_test.go`。

## 非目标

- 不改 scope key 规则与 prune 语义（除 `--match` 限定外）。
