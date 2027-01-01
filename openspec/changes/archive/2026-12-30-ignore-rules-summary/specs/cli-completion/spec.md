# Spec Delta

## ADDED Requirements

### Requirement: 补全脚本包含 ignore rules 的 --source 与 --count
三种 shell 的补全脚本 MUST 为 `ignore rules` 提供 `--count` 与 `--source` 选项，并在 `--source` 的取值提示中包含 `default`、`global`、`repo`。

#### Scenario: 补全含忽略规则过滤与计数
- **WHEN** 用户运行 `diffwalk completion bash|zsh|fish`
- **THEN** `ignore:rules` 的选项列表中出现 `--count` 与 `--source`，且 `--source` 的取值提示含 `default`、`global`、`repo`
