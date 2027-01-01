# Spec Delta

## ADDED Requirements

### Requirement: 补全脚本包含 author 排序键

三种 shell 的补全脚本 MUST 在 `comment list` 与 `comment summary` 的 `--sort` 提示中包含 `author`。

#### Scenario: 补全含 author
- **WHEN** 用户运行 `diffwalk completion bash|zsh|fish`
- **THEN** `comment:list` 与 `comment:summary` 的 `--sort` 提示含 `author`
