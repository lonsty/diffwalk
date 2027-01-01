# Spec Delta

## ADDED Requirements

### Requirement: ignore rules --source 与 --count
`diffwalk ignore rules --source SOURCE`（可重复，取值 `default`/`global`/`repo`）SHALL 只输出
该来源的规则（文本、`--json` 的 `rules` 与 `--jsonl`；`--json` 的 `source`/`path`/`repoPath`/
`repoRules` 元数据保持完整），未知来源、缺失值（含后跟另一选项如 `--source --count`）MUST 以退出码 2 失败。`--count` SHALL 只输出计数：文本
`<N> rules`（1 条为 `1 rule`），`--json` 输出 `{total,negated,default,global,repo}`（组合
`--source` 时为过滤后计数）；`--count` 与 `--jsonl` 互斥（exit 2）。

#### Scenario: 按来源过滤
- **WHEN** 全局配置与 `.diffwalkignore` 都存在，运行 `diffwalk ignore rules --source repo --jsonl`
- **THEN** 每行都是 `"source":"repo"` 的规则

#### Scenario: 计数
- **WHEN** 运行 `diffwalk ignore rules --count --json`
- **THEN** 输出 `total`/`negated`/`default`/`global`/`repo` 且 `total` 等于各来源之和

#### Scenario: 缺失或未知来源
- **WHEN** 运行 `diffwalk ignore rules --source`、`diffwalk ignore rules --source --count` 或 `diffwalk ignore rules --source bogus`
- **THEN** 退出码 2，stderr 提示 `--source needs a value` 或 `unknown --source`

#### Scenario: 文本输出写错误
- **WHEN** `diffwalk ignore rules` 的 stdout 写入失败
- **THEN** 返回退出码 1 并在 stderr 报告错误（与 `--count` 一致）
