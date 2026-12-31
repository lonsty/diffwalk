# Spec Delta

## ADDED Requirements

### Requirement: 补全脚本包含 comment resolve/reopen --stdin

三种 shell 的补全脚本 MUST 为 `comment resolve` 与 `comment reopen` 提供 `--stdin` 标志。

#### Scenario: resolve/reopen 补全含 --stdin
- **WHEN** 用户运行 `diffwalk completion bash|zsh|fish`
- **THEN** 输出中 `--stdin` 出现在 comment resolve 与 comment reopen 的选项列表里
