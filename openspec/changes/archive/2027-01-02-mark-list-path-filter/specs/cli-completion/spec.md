# Spec Delta

## ADDED Requirements

### Requirement: 补全脚本包含 mark list 的 --path
三种 shell 的补全脚本 MUST 为 `mark list` 提供 `--path` 选项。

#### Scenario: 补全含 mark list --path
- **WHEN** 用户运行 `diffwalk completion bash|zsh|fish`
- **THEN** `mark:list` 的选项列表中出现 `--path`
