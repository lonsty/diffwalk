# Spec Delta

## ADDED Requirements

### Requirement: diffwalk doctor 支持 --jsonl

`diffwalk doctor --jsonl` SHALL 按固定检查顺序每行输出一个 `{name,status,detail}` 对象（不含外层 `ok` 字段），退出码规则不变（无 fail 为 0，有 fail 为 1，用法错误为 2）；`--jsonl` 与 `--json` 同时使用 MUST 以退出码 2 失败并说明互斥；`doctor` 仍 MUST NOT 创建数据库或目录。

#### Scenario: doctor jsonl 逐行
- **WHEN** 用户运行 `diffwalk doctor --jsonl`
- **THEN** 输出行数等于检查项数并依次为 version/git/delta/repo/ignore/store/claude/env，每行可解析且含 name/status/detail，退出码与文本模式一致

#### Scenario: doctor jsonl 互斥
- **WHEN** 用户运行 `diffwalk doctor --json --jsonl`
- **THEN** 以退出码 2 失败并说明互斥
