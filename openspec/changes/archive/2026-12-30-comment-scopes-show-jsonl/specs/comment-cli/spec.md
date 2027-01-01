# Spec Delta

## ADDED Requirements

### Requirement: comment scopes 与 show 支持 --jsonl 逐条输出

`diffwalk comment scopes --jsonl` SHALL 按排序/过滤/分页后的顺序逐条输出紧凑 JSON 对象（字段与 `--json` 数组元素一致，空结果输出 0 行）；`diffwalk comment show <id>... --jsonl` SHALL 按输入顺序逐条输出 `cliComment` 对象（与 `show --json` 的对象逐字段一致，含 outdated/outdatedUnknown；单个 id 也输出一行对象）。`--jsonl` MUST 与 `--json` 互斥；`scopes --jsonl` 与 `--prune` 互斥（退出码 2）。`show --jsonl` 在任一 id 缺失时 MUST 以退出码 1 失败且不输出部分行。

#### Scenario: scopes 与 show 的 JSONL 一致

- **WHEN** 用户运行 `diffwalk comment scopes --json` 与 `--jsonl`，以及 `diffwalk comment show <id> --json` 与 `--jsonl`
- **THEN** `scopes --jsonl` 每行对象与 `--json` 数组元素按顺序逐字段一致；`show --jsonl` 每行对象与 `show --json` 的对象逐字段一致

#### Scenario: 互斥与失败

- **WHEN** 用户运行 `comment scopes --jsonl --json`、`comment scopes --prune --jsonl --as Claude` 或 `comment show <id> --jsonl --json`
- **THEN** 以退出码 2 失败并说明互斥；`show` 含缺失 id 时以退出码 1 失败且无输出
