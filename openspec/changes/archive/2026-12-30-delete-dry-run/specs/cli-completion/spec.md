# Spec Delta

## ADDED Requirements

### Requirement: 补全脚本保留 delete --stdin/--seq 的 --dry-run

三种 shell 的补全脚本 MUST 继续为 `comment delete` 提供 `--dry-run`（`--stdin` 与 `--seq` 也可使用）。

#### Scenario: 补全含 dry-run

- **WHEN** 用户运行 `diffwalk completion bash|zsh|fish`
- **THEN** `comment:delete` 的选项列表中出现 `--dry-run`
