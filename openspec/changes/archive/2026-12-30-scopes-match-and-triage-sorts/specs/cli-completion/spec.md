# Spec Delta

## ADDED Requirements

### Requirement: 补全脚本同步新增排序取值

三种 shell 的补全脚本 MUST 同步新增排序取值：`comment list` 的 `--sort` 取值含 `replies`；`mark list` 的 `--sort` 取值含 `low`/`reviewed`/`unreviewed`；`comment review` 的 `--sort` 取值含 `low`/`reviewed`/`unreviewed`/`comments`。bash 平铺候选 MUST 包含这些取值词，zsh/fish MUST 能补全这些取值。

#### Scenario: 新排序值出现在补全中
- **WHEN** 用户运行 `diffwalk completion bash|zsh|fish`
- **THEN** 输出含 `replies`、`low`、`reviewed`、`unreviewed`、`comments` 取值提示
