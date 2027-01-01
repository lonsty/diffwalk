# Spec Delta

## ADDED Requirements

### Requirement: 补全脚本包含 review 与 summary 新排序键

三种 shell 的补全脚本 MUST 在 `comment review` 的 `--sort` 提示中包含 `open`、`outdated`、`unresolved`，并在 `comment summary` 的 `--sort` 提示中包含 `unresolved`。

#### Scenario: 补全含 triage 排序键

- **WHEN** 用户运行 `diffwalk completion bash|zsh|fish`
- **THEN** `comment:review` 的 `--sort` 提示含 `open`、`outdated` 与 `unresolved`，`comment:summary` 的 `--sort` 提示含 `unresolved`
