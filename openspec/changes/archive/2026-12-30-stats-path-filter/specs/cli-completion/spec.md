# Spec Delta

## ADDED Requirements

### Requirement: 补全脚本包含 stats 的 --path
三种 shell 的补全脚本 MUST 为 `stats` 提供 `--path` 选项。

#### Scenario: 补全含 stats --path
- **WHEN** 用户运行 `diffwalk completion bash|zsh|fish`
- **THEN** `stats` 的选项列表中出现 `--path`
