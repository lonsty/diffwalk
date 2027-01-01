# Proposal: ignore rules --count 与 --source 过滤

## 背景

`diffwalk ignore rules` 一次打印全部规则（默认 ~40 条内置规则 + 用户/仓库规则），
脚本想统计"有多少条生效规则、其中多少条否定/多少来自 repo"需自行解析；
另用户排查某规则来自全局还是 .diffwalkignore 时只能肉眼数行。

## 目标

- `diffwalk ignore rules --source global|default|repo`（可重复，逗号切分）：
  只输出该来源的规则（`default` 表示内置默认来源，`global` 用户配置，
  `repo` .diffwalkignore）；`--json` 顶层 `rules` 过滤，但 `source`/`path`/
  `repoPath`/`repoRules` 元数据保持完整（`repoRules` 不被 --source 影响？为一致性：
  `--source` 只过滤 `rules` 列表，元数据字段完整）；`--jsonl` 每行过滤后；
  文本同样只打印过滤后的规则行。未知来源 exit 2。
- `diffwalk ignore rules --count [--json]`：文本输出 `<N> rules`（1 条为
  `1 rule`）；`--json` 输出 `{total,negated,repo,default,global}`（各来源计数与
  否定规则数）；与 `--source` 组合时计数为过滤后的集合；与 `--jsonl` 互斥 exit 2。
- README Ignore CLI、usage、completion（ignore rules 加 `--source`/`--count`）、测试
  `cmd/diffwalk/ignore_rules_filter_test.go`。

## 非目标

- 不改 ignore 规则解析、匹配与层级合并语义。
