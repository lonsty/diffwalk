# Spec Delta

## ADDED Requirements

### Requirement: 补全脚本包含 comment summary --by-author

三种 shell 的补全脚本 MUST 为 `comment summary` 提供 `--by-author`。

#### Scenario: 补全含 by-author

- **WHEN** 用户运行 `diffwalk completion bash|zsh|fish`
- **THEN** 对应 summary 选项列表中出现 `--by-author`
