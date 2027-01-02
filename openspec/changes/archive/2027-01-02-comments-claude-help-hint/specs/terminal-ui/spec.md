# Spec Delta

## ADDED Requirements

### Requirement: 评论总览与 Claude 会话页显示 ? help 提示
TUI 的评论总览页（comments）与 Claude 会话页（claude sessions）在默认 state 的 footer 提示末尾、返回键提示之前 SHALL 显示 `? help` 键帽提示（与树页、diff 页、仓库选择页一致），`?` 键本身 MUST 继续打开全局 keymap 帮助覆盖层；`?` 提示 MUST NOT 进入 `--help` 键表（`Usage: false`）或帮助页/README 键表；该两页其它 hint 与顺序、`help` 覆盖层、`--help` 输出 MUST 保持不变。

#### Scenario: 评论总览页显示 ? help
- **WHEN** 用户在评论总览页（默认、非过滤/非确认态）
- **THEN** footer 提示包含 `? help`，位于 `esc back` 之前；按 `?` 打开 keymap 帮助覆盖层

#### Scenario: Claude 会话页显示 ? help
- **WHEN** 用户在 Claude 会话页（默认、非过滤态）
- **THEN** footer 提示包含 `? help`，位于 `esc cancel` 之前；按 `?` 打开 keymap 帮助覆盖层

#### Scenario: --help 键表不变
- **WHEN** 运行 `diffwalk help keys` 或查看 `--help`
- **THEN** 新增的两个 help hint 表项不出现（`Usage: false`），输出与既有内容一致
