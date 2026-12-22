## MODIFIED Requirements

### Requirement: 范围推导与 --scope 覆盖
`diffwalk comment` 的 `list` 默认使用与 TUI 相同的范围身份规则从当前工作树推导当前范围：base 取 `DIFFWALK_BASE`、否则 `AutoBase`，head 为 working tree，比较模式取 `DIFFWALK_COMPARE`、默认为 two-dot，按 `reviewIdentity` 生成 MR 或 range key；`--base`/`--head` 传入分支名（含远端跟踪分支）且两端为不同分支时按 MR 身份规则聚合；传入纯 commit hash 时该端没有分支名，按解析后 commit 生成 range key，working tree 端固定为 `WT`。需要操作其他范围时 MUST 支持 `--scope <key>` 显式指定；`--scope` 的 key 形式为 `list/list --json` 所展示的范围键，且导出/发送文本头部 MUST 给出当前范围可直接复制的 `--scope` 提示行。`--base`、`--head`、`--compare` 标志 MAY 覆盖默认推导，其语义与 TUI 的 ref 选择与比较模式一致。`show`/`reply`/`resolve`/`reopen`/`delete` 通过评论 ID 定位评论，MUST 仅允许操作属于当前仓库的评论，跨仓库或不存在的 ID MUST 以非零退出码失败。

#### Scenario: 默认推导当前 MR 范围
- **WHEN** 用户在检出 `feature/x` 的工作树以相对 `origin/master` 的分支对创建过评论，随后运行 `diffwalk comment list`
- **THEN** 列出的评论与 TUI 在相同工作树与分支对下显示的是同一组评论

#### Scenario: 分支名参数仍推导为 MR
- **WHEN** 用户运行 `diffwalk comment list --base master --head feature/x`，仓库当前检出 `feature/x`
- **THEN** 推导出的范围键为 `master...feature/x`，与默认分支对 MR 的评论一致

#### Scenario: detached HEAD 或 base 无分支名时退回 range key
- **WHEN** 仓库处于 detached HEAD，或 `--base` 传入无法归到分支的 commit hash
- **THEN** 推导出的范围键按解析后的 commit 生成（working tree 端为 `WT`），不与任何分支 MR 共享评论

#### Scenario: 显式指定范围
- **WHEN** 用户运行 `diffwalk comment list --scope master...feature/y`
- **THEN** 列出 `master...feature/y` 范围的评论，不受当前检出分支影响

#### Scenario: 不能操作其他仓库的评论
- **WHEN** 仓库 B 中运行 `diffwalk comment resolve <仓库 A 的评论 ID> --as Claude`
- **THEN** 命令以非零退出码失败，说明当前仓库不存在该评论，仓库 A 的评论不变
