# Spec Delta

## ADDED Requirements

### Requirement: comment scopes --match 过滤与 updatedAt
`diffwalk comment scopes --match QUERY` SHALL 仅保留全部空格分词 term（大小写不敏感）都出现在
scope key、kind 或 mode 中的 scope，可与 `--empty`/`--sort`/`--reverse`/分页/`--json`/`--jsonl`
组合；`--prune --match QUERY` SHALL 把 prune 候选限定为匹配的 scope（命名 key 仍需存在于
匹配结果，否则按未找到处理）。`comment scopes --json` 与 `--jsonl` 每行 SHALL 含 `updatedAt` 字段（RFC3339；
零时间输出空字符串，与既有行为一致）。

#### Scenario: 按关键字过滤
- **WHEN** 存在 scope `master...feature/x`（mr）与 `HEAD~1..HEAD`（range），运行
  `diffwalk comment scopes --match feature --jsonl`
- **THEN** 仅输出包含 `feature` 的 scope 行，每行含 `updatedAt`

#### Scenario: prune 限定
- **WHEN** 两个空 scope 都存在，运行 `diffwalk comment scopes --prune --empty --match feature --dry-run`
- **THEN** 仅匹配 `feature` 的空 scope 出现在候选输出中
