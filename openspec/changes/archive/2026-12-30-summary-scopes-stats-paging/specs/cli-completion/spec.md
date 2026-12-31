# Spec Delta

## ADDED Requirements

### Requirement: 补全脚本包含 summary/scopes/stats 的 --limit/--offset

三种 shell 的补全脚本 MUST 为 `comment summary`、`comment scopes` 与 `stats` 提供 `--limit` 与 `--offset` 选项。

#### Scenario: 补全含 limit/offset

- **WHEN** 用户运行 `diffwalk completion bash|zsh|fish`
- **THEN** 三种 shell 的对应选项列表中都出现 `--limit` 与 `--offset`
