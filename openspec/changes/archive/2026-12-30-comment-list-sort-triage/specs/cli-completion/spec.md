# Spec Delta

## ADDED Requirements

### Requirement: 补全脚本包含 list --sort 新键

三种 shell 的补全脚本 MUST 在 `comment list` 的 `--sort` 提示中包含 `unresolved`、`open`、`outdated`。

#### Scenario: 补全含排序键

- **WHEN** 用户运行 `diffwalk completion bash|zsh|fish`
- **THEN** `comment:list` 的 `--sort` 提示包含 `unresolved`、`open` 与 `outdated`
