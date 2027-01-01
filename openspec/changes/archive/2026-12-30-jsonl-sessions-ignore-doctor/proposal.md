# Proposal: sessions / ignore rules|path / doctor 的 --jsonl 流式输出

## 目标

把已在 list/export/summary/review/scopes/show/stats/mark list/ignore check 上统一的 `--jsonl` 契约补齐到剩余诊断类命令：
- `diffwalk comment sessions --jsonl`：每行一个 `cliSession` 对象；
- `diffwalk ignore rules --jsonl`：每行一个规则对象（`line/pattern/negate/dirOnly/anchored/source`），来源/repo 等元信息保留在 `--json`；
- `diffwalk ignore path --jsonl`：一行 `ignorePathResult` 对象；
- `diffwalk doctor --jsonl`：每行一个 `doctorCheck` 对象（不含外层 `ok`），退出码仍按是否有 fail。

统一冲突规则：`--jsonl` 与 `--json` 互斥（退出 2）。

## 背景

所有面向脚本/Agent 的查询命令都已经支持逐行 JSON 流（无匹配输出为空），便于管道和逐条处理；`comment sessions`、`ignore rules/path`、`doctor` 仍只能整块 `--json`。成熟 CLI（gh、kubectl、cargo）普遍对列表型输出提供逐行/逐项流式格式。

## 范围

- `cmdSessions`、`cmdRules`、`cmdPath`、`doctorCLI` 增加 `--jsonl` 分支与互斥校验。
- completion 的 sessions/doctor/rules/path 选项补充 `--jsonl`；usage、README 同步。
- 新增测试覆盖各命令 `--jsonl` 逐行输出、与 `--json` 互斥及 doctor 退出码。

## 非目标

- 不改 `--json` 既有结构；`ignore check --jsonl` 既有语义不变。
