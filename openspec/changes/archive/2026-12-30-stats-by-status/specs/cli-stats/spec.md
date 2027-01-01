# Spec Delta

## ADDED Requirements

### Requirement: stats 支持 --by-status 按文件状态分组

`diffwalk stats` SHALL 接受 `--by-status`：按当前变更集文件的显示状态字母（A/M/D/R/?，复制/类型变更由解析器归一为 A/M）分组，每组给出 files/added/deleted/lowAttention；与 `--by-dir` 互斥（退出 2）。`--sort`/`--reverse`/`--limit/--offset`/`--jsonl` 与 `--by-dir` 规则一致（`--jsonl` 与分页要求二者之一）。文本在总计后输出 `status files added deleted low` 表；`--json` 输出 `byStatus: true` 与 `statuses` 数组；`--jsonl` 每行输出一个状态对象。

#### Scenario: 按状态分组输出

- **WHEN** 变更集含新增、修改、删除文件，用户运行 `diffwalk stats --by-status`
- **THEN** 总计后出现状态表，各状态的 files/added/deleted/low 与文件一致

#### Scenario: 互斥与分页排序

- **WHEN** 用户同时给出 `--by-dir` 与 `--by-status`，或对 `--by-status` 使用 `--sort files`/`--limit`/`--jsonl`
- **THEN** 前两种互斥以退出码 2 失败；排序、分页与 JSONL 按与 `--by-dir` 相同规则生效
