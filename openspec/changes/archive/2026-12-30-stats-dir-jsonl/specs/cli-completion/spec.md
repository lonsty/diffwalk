# Spec Delta

## ADDED Requirements

### Requirement: 补全脚本包含 stats --jsonl 与 --sort 新取值

三种 shell 的补全脚本 MUST 为 `stats` 提供 `--jsonl` 选项，且 `--sort` 的取值提示与校验列表 MUST 包含 `avg` 与 `attention`。

#### Scenario: 补全含 --jsonl 与新排序键

- **WHEN** 用户运行 `diffwalk completion bash|zsh|fish`
- **THEN** stats 选项列表出现 `--jsonl`，`--sort` 取值提示包含 `avg` 与 `attention`
