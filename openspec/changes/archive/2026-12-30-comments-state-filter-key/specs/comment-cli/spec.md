# Spec Delta

## ADDED Requirements

### Requirement: comment export --exclude-outdated
`diffwalk comment export --exclude-outdated` SHALL 从导出选择中排除所有 outdated 评论，
对文本、`--json`、`--jsonl`、`--diff` 与 `--out` 输出一致生效；与 `--status outdated`
组合 MUST 以退出码 2 拒绝（`--status unresolved` 允许并收窄为 open）；在 outdated 状态
未知（显式 `--scope` 或无法派生）时 MUST 以退出码 1 失败并给出对应提示。

#### Scenario: 排除 outdated
- **WHEN** 当前范围含一个 open、一个 resolved 和一个 outdated 评论，运行
  `diffwalk comment export --status unresolved --exclude-outdated`
- **THEN** 导出只包含 open 评论，outdated 评论不出现

#### Scenario: 与 --status outdated 互斥
- **WHEN** 运行 `diffwalk comment export --status outdated --exclude-outdated`
- **THEN** 退出码 2 并在 stderr 说明互斥
