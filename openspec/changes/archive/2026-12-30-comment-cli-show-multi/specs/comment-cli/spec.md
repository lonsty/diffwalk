# Spec Delta

## ADDED Requirements

### Requirement: comment show 支持多个评论 ID

`diffwalk comment show <id>...` SHALL 接受一个或多个评论 ID（空格或逗号分隔，重复去重并保留首次出现顺序），至少一个，无位置参数 MUST 以退出码 2 失败并提示需要至少一个 ID；任一 ID 不存在（或属于其它仓库）MUST 以退出码 1 失败并在标准错误点名该缺失 ID，MUST NOT 输出部分结果；单个 ID 时文本输出与 `--json` 对象 MUST 与旧行为逐字节一致；多个 ID 时文本 MUST 按输入顺序逐块输出（每块同单 ID 字段，块间一个空行），`--json` MUST 输出与输入顺序一致的 `cliComment` 数组；每个条目的 `scope` MUST 为其自身所属范围键，outdated 仅在其所属范围等于评估范围时计算（否则 `outdatedUnknown` 为 true）；命令 MUST NOT 修改数据库。

#### Scenario: 多个 ID 文本与 JSON
- **WHEN** 仓库中有两个评论 id1、id2，用户运行 `diffwalk comment show id1 id2` 与 `diffwalk comment show id1,id2 --json`
- **THEN** 文本按 id1 后 id2 各输出一块、块间空一行，退出码 0；JSON 为长度 2 的数组且顺序为 id1、id2

#### Scenario: 缺失 ID 与无参数
- **WHEN** 用户运行 `diffwalk comment show id1 missing` 或 `diffwalk comment show`
- **THEN** 前者退出码 1，标准错误点名 missing，标准输出为空；后者退出码 2 并提示需要评论 ID

#### Scenario: 单 ID 兼容
- **WHEN** 用户运行 `diffwalk comment show id1` 与 `diffwalk comment show id1 --json`
- **THEN** 输出与旧单 ID 行为完全一致（文本块、JSON 对象）
