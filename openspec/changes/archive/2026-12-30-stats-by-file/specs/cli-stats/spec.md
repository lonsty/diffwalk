# Spec Delta

## ADDED Requirements

### Requirement: diffwalk stats --by-file 文件明细
`diffwalk stats --by-file` SHALL 追加以文件为行的表（`path`、`status`、`added`、
`deleted`、`low`），与 `--by-dir`/`--by-status` 互斥（exit 2）；行支持 `--sort
path|status|added|deleted|low`（path 升序默认、status 按文件列表顺序 A/D/M/R/?、added/deleted 降序、
low 低关注在前，tie 按 path）、`--reverse`、`--limit/--offset` 分页与 `--jsonl`
每行 `{path,status,added,deleted,lowAttention}`；`--json` 增加 `byFile: true` 与
`fileRows` 数组；`--path` 过滤、空白视图与摘要计数同样生效。

#### Scenario: 按 added 排序的文件明细
- **WHEN** 变更集含 `a.txt`(+2 -1) 与 `sub/b.txt`(+1)，运行 `diffwalk stats --by-file --sort added`
- **THEN** 文本表首行为 `a.txt`，次行为 `sub/b.txt`

#### Scenario: 互斥与 JSONL
- **WHEN** 运行 `diffwalk stats --by-file --by-dir` 或 `diffwalk stats --by-file --jsonl`
- **THEN** 前者退出 2；后者每行输出一个 `{path,status,added,deleted,lowAttention}` 对象
