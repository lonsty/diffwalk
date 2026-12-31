# Spec Delta

## ADDED Requirements

### Requirement: 补全脚本包含 comment delete --stdin

三种 shell 的补全脚本 MUST 为 `comment delete` 提供 `--stdin` 标志。

#### Scenario: delete 补全含 --stdin
- **WHEN** 用户运行 `diffwalk completion bash|zsh|fish`
- **THEN** 输出含 `--stdin` 且位于 comment delete 的选项列表中
