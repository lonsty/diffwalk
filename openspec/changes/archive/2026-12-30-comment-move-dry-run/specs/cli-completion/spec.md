# Spec Delta

## ADDED Requirements

### Requirement: 补全脚本包含 comment move --dry-run

三种 shell 的补全脚本 MUST 为 `comment move` 提供 `--dry-run`。

#### Scenario: 补全含 dry-run

- **WHEN** 用户运行 `diffwalk completion bash|zsh|fish`
- **THEN** `comment:move` 的选项列表中出现 `--dry-run`
