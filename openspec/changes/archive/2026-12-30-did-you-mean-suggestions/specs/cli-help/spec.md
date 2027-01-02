# Spec Delta

## ADDED Requirements

### Requirement: 未知子命令与 flag 的拼写建议
未知子命令、未知 flag、未知 help topic 的 stderr 报错 SHALL 在存在足够接近的候选时追加 `did you mean` 建议（编辑距离阈值：按候选长度：候选 <=4 字符时距离 <=1、否则 <=2，最多 2 个），无近似候选时不追加；建议 MUST 不改变退出码（2）与 usage 输出。

#### Scenario: 未知子命令提示最近似候选
- **WHEN** 用户运行 `diffwalk comment lis` 或 `diffwalk mark addd`
- **THEN** stderr 含 `unknown subcommand "lis"` 与建议 `list`（`did you mean "list"?`），退出码 2

#### Scenario: 未知 flag 提示最近似 flag
- **WHEN** 用户运行 `diffwalk comment list --jason`
- **THEN** stderr 含 `unknown flag --jason` 与建议 `--json`，退出码 2

#### Scenario: 无近似候选不提示
- **WHEN** 用户运行 `diffwalk comment zzzzzzz`
- **THEN** stderr 含 `unknown subcommand` 且不含 `did you mean`
