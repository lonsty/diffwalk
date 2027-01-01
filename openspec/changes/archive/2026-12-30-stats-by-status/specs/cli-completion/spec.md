# Spec Delta

## ADDED Requirements

### Requirement: 补全脚本包含 stats --by-status

三种 shell 的补全脚本 MUST 为 `stats` 提供 `--by-status`。

#### Scenario: 补全含 by-status

- **WHEN** 用户运行 `diffwalk completion bash|zsh|fish`
- **THEN** stats 选项列表中出现 `--by-status`
