# Spec Delta

## ADDED Requirements

### Requirement: 补全脚本保留 resolve/reopen --stdin 的 --dry-run

三种 shell 的补全脚本 MUST 继续为 `comment resolve`/`comment reopen` 提供 `--dry-run`（`--stdin` 也可使用）。

#### Scenario: 补全含 dry-run

- **WHEN** 用户运行 `diffwalk completion bash|zsh|fish`
- **THEN** `comment:resolve` 与 `comment:reopen` 的选项列表中出现 `--dry-run`
