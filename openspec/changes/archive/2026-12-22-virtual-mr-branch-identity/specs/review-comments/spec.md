## MODIFIED Requirements

### Requirement: 审阅（MR）身份
系统 SHALL 为分支对比较建立审阅（MR）身份：当 base 端带有分支名（无论是否固定到该分支的某个 commit）且 head 是检出分支上的 working tree 或分支引用（无论是否固定到该分支的某个 commit）时，评论与审阅标记按 `(比较模式, base 分支名, head 分支名)` 归为同一个 MR；同一分支对无论通过 working tree、分支 tip 还是该分支上的某个固定 commit 选择，MUST 落到同一个 MR 并共享评论与审阅标记，分支推进（新提交、fetch、rebase）与 base/head 固定 commit 的选择 MUST NOT 改变 MR 键。同一分支内固定到某个 commit 的范围（如快捷项 `HEAD~n..HEAD`）MUST 保持按解析后 commit 计算的 range key；只有 head 是 detached HEAD 的 working tree、base 端无法确定分支名、或同一分支内带固定 commit 的提交范围时 MUST 使用按解析后 commit 计算的稳定 range key，MUST NOT 与任何 MR 共享评论。two-dot 与 three-dot 模式 MUST 各自拥有独立的 MR 评论集。切换检出的 feature 分支或改变分支对 MUST NOT 显示或导出其他 MR 的评论。

#### Scenario: 同一分支对的多入口归为同一 MR
- **WHEN** 用户先以 base `origin/master`、head working tree（检出 `feature/x`）添加评论，随后改为选择 `origin/master` 与 `feature/x` 分支 tip，再重启重新打开 working tree 目标
- **THEN** 三个入口加载到同一个 MR 的同一组评论与审阅标记

#### Scenario: base 或 head 固定到分支上的历史提交仍属同一 MR
- **WHEN** 用户以 `origin/master@5b914ab ⇣1` 固定 base、head 为 `feature/x` 的 working tree 或分支 tip（或固定到该分支上的某个提交），与纯分支对的 `origin/master...feature/x` 是同一分支对
- **THEN** 所有组合加载同一个 MR 的评论与审阅标记；基线与 head 分支前进（新提交或 fetch）后 scope 键保持不变，评论仍按锚定侧内容重新判定 active/outdated

#### Scenario: 切换 feature 分支隔离评论
- **WHEN** 用户在 `feature/x` 的 working tree 上添加评论后检出 `feature/y`
- **THEN** 当前 MR 不显示也不导出 `feature/x` 的评论，切回 `feature/x` 时原评论恢复

#### Scenario: 比较模式仍隔离
- **WHEN** 用户在三 dot 模式添加评论后切换到 two-dot 模式
- **THEN** 当前 MR 不显示也不导出 three-dot 的评论，切回 three-dot 时原评论恢复

#### Scenario: 非分支对比较不共享评论
- **WHEN** head 是 detached HEAD 的 working tree，或 base 端无法确定分支名
- **THEN** 评论按解析后的 commit 对（working tree 用 `wt@<HEAD>`）存储，不与同名的分支 MR 混用
