# Spec Delta

## ADDED Requirements

### Requirement: comment sessions 支持 --jsonl 逐条输出

`diffwalk comment sessions --jsonl` SHALL 每行输出一个与 `--json` 数组元素逐字段一致的 `cliSession` 紧凑 JSON 对象，顺序与 `--json` 相同（`--match` 过滤同样生效）；无会话时输出为空（不打印 `no running Claude sessions`），退出 0；`--jsonl` 与 `--json` 同时使用 MUST 以退出码 2 失败并说明互斥。

#### Scenario: sessions 逐行输出
- **WHEN** 存在两个匹配会话，用户运行 `diffwalk comment sessions --jsonl` 与 `diffwalk comment sessions --match X --jsonl`
- **THEN** 每行一个可解析的 `cliSession` 对象，`--match` 只输出匹配行；无会话时输出为空

#### Scenario: sessions jsonl 与 json 互斥
- **WHEN** 用户运行 `diffwalk comment sessions --json --jsonl`
- **THEN** 退出码 2，stderr 说明互斥
