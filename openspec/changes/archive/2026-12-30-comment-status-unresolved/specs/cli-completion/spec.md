# Spec Delta

## ADDED Requirements

### Requirement: 补全脚本 --status 取值包含 unresolved

三种 shell 的补全脚本 MUST 在所有 `--status` 取值提示中包含 `unresolved`（comment list/export/summary/review/delete；`send` 只提示 `open`）。

#### Scenario: unresolved 出现在补全中
- **WHEN** 用户运行 `diffwalk completion bash|zsh|fish`
- **THEN** 输出含 `unresolved` 作为 `--status` 的候选值词
