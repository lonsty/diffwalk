# Spec Delta

## ADDED Requirements

### Requirement: 补全脚本包含 sessions/rules/path/doctor 的 --jsonl

三种 shell 的补全脚本 MUST 为 `comment sessions`、`ignore rules`、`ignore path` 与 `doctor` 提供 `--jsonl` 选项。

#### Scenario: 补全含诊断 jsonl
- **WHEN** 用户运行 `diffwalk completion bash|zsh|fish`
- **THEN** 上述四个命令的选项列表中出现 `--jsonl`
