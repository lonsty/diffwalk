# Spec Delta

## ADDED Requirements

### Requirement: 补全脚本包含 mark list 与 comment review 的 --limit/--offset

三种 shell 的补全脚本 MUST 为 `mark list` 与 `comment review` 提供 `--limit` 与 `--offset` 值型标志。

#### Scenario: limit/offset 出现在补全中
- **WHEN** 用户运行 `diffwalk completion bash|zsh|fish`
- **THEN** 输出含 `--limit` 与 `--offset`，且 zsh/fish 在对应子命令的选项列表中出现
