# Spec Delta

## ADDED Requirements

### Requirement: 查询历史跨会话持久化
TUI 的查询/过滤输入（树过滤、diff 搜索、comments 过滤、picker/repo/help/claude 过滤）在 Enter 提交非空查询时 SHALL 将其记入 `$DIFFWALK_HOME/history.json`，每类输入最多保留最近 50 条并忽略与上一条相同的重复项；启动 `ui.New` 时 SHALL 读回历史并通过 ↑/↓ 恢复回溯，文件不存在视为空历史。`history.json` 损坏或不可读时 MUST 以空历史继续运行并在树页状态栏显示一次 `history: <err>` notice；写入 MUST 通过临时文件 + rename 原子替换，失败时保留内存历史并显示一次 notice。`: ` 行号跳转输入 MUST NOT 持久化历史。

#### Scenario: 重启后恢复历史
- **WHEN** 用户先在树过滤输入 `*.go` 并 Enter，退出后重新启动 TUI，再按 ↑
- **THEN** 树过滤输入恢复为 `*.go`，且 `$DIFFWALK_HOME/history.json` 含 `"tree-filter":["*.go"]`

#### Scenario: 损坏文件回退
- **WHEN** `history.json` 内容不是合法 JSON，启动 TUI
- **THEN** 界面正常启动，树页状态栏显示 `history: ` 开头的错误 notice，↑ 无历史可回溯

#### Scenario: Esc 不记录
- **WHEN** 在查询输入中键入文字后按 Esc 清空并离开输入
- **THEN** 该文字不写入 `history.json`，也不出现在之后的历史回溯中
