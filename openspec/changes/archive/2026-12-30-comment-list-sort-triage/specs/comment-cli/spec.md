# Spec Delta

## ADDED Requirements

### Requirement: comment list --sort 支持 unresolved/open/outdated

`diffwalk comment list --sort` SHALL 接受 `unresolved`、`open`、`outdated`：`unresolved` 把未解决（open 与 outdated）排在 resolved 前，`open` 把 open 排最前，`outdated` 把 outdated 排最前，同类按默认 path 顺序（path → line → created → id）作为 tie-break，`--reverse` 反转最终顺序。`open` 与 `outdated` 需要可推导的 outdated 状态，无法推导（如显式 `--scope`）时 MUST 以退出码 1 失败；未知 `--sort` 值 MUST 以退出码 2 失败并列出全部键。

#### Scenario: 未解决优先排序

- **WHEN** 当前范围有 open、outdated、resolved 各一条评论，用户运行 `diffwalk comment list --sort unresolved`
- **THEN** open 与 outdated 排在 resolved 前，open/outdated 之间与 resolved 之后按路径顺序排列

#### Scenario: open/outdated 优先与 --reverse

- **WHEN** 用户运行 `diffwalk comment list --sort open`、`--sort outdated` 或加 `--reverse`
- **THEN** 对应状态的行排在最前，`--reverse` 反转结果；显式 `--scope` 下 `--sort open`/`--sort outdated` 以退出码 1 失败
