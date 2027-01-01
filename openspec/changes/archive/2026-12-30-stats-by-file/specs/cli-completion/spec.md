# Spec Delta

## ADDED Requirements

### Requirement: 补全脚本包含 stats 的 --by-file 与 status 排序值
三种 shell 的补全脚本 MUST 为 `stats` 提供 `--by-file` 选项，并在 `--sort` 取值提示中包含 `status`。

#### Scenario: 补全含 stats --by-file
- **WHEN** 用户运行 `diffwalk completion bash|zsh|fish`
- **THEN** `stats` 的选项列表中出现 `--by-file`，`--sort` 提示含 `status`
