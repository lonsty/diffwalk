# Spec Delta

## ADDED Requirements

### Requirement: ignore rules 与 ignore path 支持 --jsonl

`diffwalk ignore rules --jsonl` SHALL 每行输出一个有效规则对象（字段同 `--json` 的 `rules` 元素：`line/pattern/negate/dirOnly/anchored/source`），顺序与 `rules` 相同；无规则时输出为空。`diffwalk ignore path --jsonl` SHALL 输出一行与 `--json` 对象逐字段一致的 `ignorePathResult`。两者 `--jsonl` 与 `--json` 互斥，同时使用 MUST 以退出码 2 失败；既有错误（配置为目录等）仍退出 1。

#### Scenario: rules 与 path 逐行输出
- **WHEN** 存在有效规则，用户运行 `diffwalk ignore rules --jsonl` 与 `diffwalk ignore path --jsonl`
- **THEN** `rules --jsonl` 每行一个规则对象且与 `--json` `rules` 数组一致；`path --jsonl` 输出一行且与 `--json` 对象一致

#### Scenario: jsonl 与 json 互斥
- **WHEN** 用户运行 `diffwalk ignore rules --json --jsonl` 或 `diffwalk ignore path --json --jsonl`
- **THEN** 均以退出码 2 失败并说明互斥
