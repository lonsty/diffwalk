# Spec Delta

## ADDED Requirements

### Requirement: 补全脚本包含 reply/edit --dry-run

三种 shell 的补全脚本 MUST 为 `comment reply` 与 `comment edit` 提供 `--dry-run`。

#### Scenario: 补全含 dry-run

- **WHEN** 用户运行 `diffwalk completion bash|zsh|fish`
- **THEN** `comment:reply` 与 `comment:edit` 的选项列表中出现 `--dry-run`
