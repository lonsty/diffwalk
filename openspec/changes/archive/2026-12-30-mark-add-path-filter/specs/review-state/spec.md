# Spec Delta

## ADDED Requirements

### Requirement: mark add/remove --path glob 批量选择
`diffwalk mark add --path PATTERN` 与 `diffwalk mark remove --path PATTERN` SHALL 选择当前比较
变更文件中匹配该 glob（`*`/`?`/`[...]` 单节，`**` 跨任意多节）的文件作为目标；`--path` 可重复
并与位置参数、`--all` 互斥（exit 2），可与 `--stdin`/`--dry-run`/`--json` 组合（stdin 路径与
pattern 匹配取并集）。无匹配时 MUST 退出 0，文本输出 `no files match <pattern>`，`--json` 输出
空 `paths`/`count: 0`。

#### Scenario: 匹配并标记
- **WHEN** 变更文件为 a.txt、b.txt、pkg/x_test.go，运行 `diffwalk mark add --path 'pkg/**' --json`
- **THEN** 仅 pkg/x_test.go 被标记，输出 `count: 1`

#### Scenario: 互斥
- **WHEN** 运行 `diffwalk mark add --all --path '*.txt'`
- **THEN** 退出码 2
