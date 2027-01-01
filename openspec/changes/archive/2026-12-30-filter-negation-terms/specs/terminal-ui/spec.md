# Spec Delta

## ADDED Requirements

### Requirement: 过滤与搜索输入支持 !term 排除词
基于空格分词 AND 匹配的过滤/搜索输入（tree 路径过滤、diff 搜索、comments overview
过滤、repo picker、claude picker、help 搜索）SHALL 支持以 `!` 开头且长度大于 1 的
排除词：任一被检字段包含该子串即视为不匹配；包含词与排除词按 AND 组合；仅由 `!` 组成的词（`!`、`!!`）
或词中出现 `!`（如 `foo!bar`）按普通词处理；匹配高亮 MUST 只标记包含词，不为排除词
加高亮。

#### Scenario: 树过滤排除测试文件
- **WHEN** 文件有 `internal/a.go`、`internal/a_test.go`、`docs/x.md`，在 tree 过滤输入 `internal !_test`
- **THEN** 只显示 `internal/a.go`

#### Scenario: diff 搜索排除与整文件回退
- **WHEN** 在 diff 搜索输入 `TWO !three`
- **THEN** 只命中含 `TWO` 且不含 `three` 的行；整文件回退计数同样只统计满足条件的行

#### Scenario: 单独 ! 为普通词
- **WHEN** 查询为 `!`
- **THEN** 按普通子串 `!` 匹配
