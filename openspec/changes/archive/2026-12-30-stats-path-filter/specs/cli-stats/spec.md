# Spec Delta

## ADDED Requirements

### Requirement: diffwalk stats --path 路径过滤
`diffwalk stats --path PATTERN`（可重复，值整体为一个 glob，不按逗号切分，支持
`--path=PATTERN`）SHALL 只统计匹配任一 PATTERN 的变更文件，匹配语义与
`mark add --path` 一致（`*`/`?`/`[...]` 单段、`**` 跨段、区分大小写）；摘要、
attention/low 拆分、`--by-dir`/`--by-status` 聚合、排序、分页与 `--json`/`--jsonl`
MUST 都基于过滤后的文件集；非法 glob 或缺失值 MUST 以退出码 2 失败；无匹配文件时
文本输出 `no files` 且退出 0。

#### Scenario: 按 glob 过滤统计
- **WHEN** 变更集含 `a.txt` 与 `pkg/b.txt`，运行 `diffwalk stats --path 'pkg/**'`
- **THEN** 摘要只计入 `pkg/b.txt`（files 为 1），`--by-dir` 只出现 `pkg`

#### Scenario: 多个 pattern 取并集且不切分逗号
- **WHEN** 运行 `diffwalk stats --path 'a.*' --path 'pkg/*'` 或 `--path '[a,b].txt'`
- **THEN** 匹配的文件取并集，含逗号的 glob 作为单个 pattern 校验与匹配

#### Scenario: 非法与缺失值
- **WHEN** 运行 `diffwalk stats --path '['` 或 `diffwalk stats --path`
- **THEN** 退出码 2，stderr 说明非法 pattern 或缺失值
