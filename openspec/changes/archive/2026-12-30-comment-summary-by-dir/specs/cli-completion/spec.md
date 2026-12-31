# Spec Delta

## ADDED Requirements

### Requirement: 补全脚本包含 summary --by-dir 与 --depth

三种 shell 的补全脚本 MUST 为 `comment summary` 提供 `--by-dir` 与 `--depth` 标志；`--depth` 作为值型选项在 zsh/fish 可单独补全（bash 平铺候选包含该标志）。

#### Scenario: summary 补全含新标志
- **WHEN** 用户运行 `diffwalk completion bash|zsh|fish`
- **THEN** 输出含 `--by-dir` 与 `--depth`
