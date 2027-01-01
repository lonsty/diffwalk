# Spec Delta

## ADDED Requirements

### Requirement: 补全脚本包含 scopes/show --jsonl

三种 shell 的补全脚本 MUST 为 `comment scopes` 与 `comment show` 提供 `--jsonl`。

#### Scenario: 补全含 jsonl

- **WHEN** 用户运行 `diffwalk completion bash|zsh|fish`
- **THEN** `comment:scopes` 与 `comment:show` 的选项列表中出现 `--jsonl`
