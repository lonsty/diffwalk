# Spec Delta

## ADDED Requirements

### Requirement: CLI 提交范围推导
`diffwalk comment list` 与 `show` MUST 支持 `--commit REF`（单 commit 范围 `REF^..REF`）与 `--commits OLDEST..NEWEST`（连续区间），推导出与 TUI 相同的 commit/commits scope key；两者 MUST 互斥，同时提供或格式无效时 MUST 以非零退出码失败。提交范围推导 MUST 始终按 two-dot 计算，并支持 outdated 派生状态。

#### Scenario: 按单 commit 查询评论
- **WHEN** 用户运行 `diffwalk comment list --commit <hash>`
- **THEN** 输出该 commit 范围（`<hash>^..<hash>`）的评论，与 TUI commit 模式同一 scope

#### Scenario: 按连续区间查询
- **WHEN** 用户运行 `diffwalk comment list --commits OLD..NEW`
- **THEN** 输出该连续区间的评论，与 TUI commits 模式同一 scope

#### Scenario: 非法组合失败
- **WHEN** 用户同时传入 `--commit` 与 `--commits`，或 `--commits` 不是 `OLD..NEW` 形式
- **THEN** 命令以非零退出码失败并输出可读错误
