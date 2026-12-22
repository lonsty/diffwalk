## MODIFIED Requirements

### Requirement: 审阅（MR）身份
系统 SHALL 为不同分支的分支对比较建立审阅（MR）身份：当 base 端带有分支名且 head 端是另一个分支（分支引用，或检出分支上的 working tree，无论是否固定到该分支的某个 commit）时，评论与审阅标记按 `(比较模式, base 分支名, head 分支名)` 归为同一个 MR；固定到分支上的历史提交、在 working tree 与分支 tip 之间切换、分支推进（新提交、fetch、rebase）MUST NOT 改变 MR 键。同一分支的比较（包括固定 commit 的 `HEAD~n..HEAD` 与两端同为该分支）MUST 使用按解析后 commit 计算的 stable range key；head 为 detached HEAD 的 working tree、base 端没有分支名（纯 commit ref）时同样 MUST 使用 range key，MUST NOT 与任何 MR 共享评论。range 键的 head 端为 working tree 时 MUST 记为 `WT`（不再携带 HEAD hash），base 端为解析后 commit，head 端为 commit 时用 hash。two-dot 与 three-dot 模式 MUST 各自拥有独立的 MR 评论集。切换检出的 feature 分支或改变分支对 MUST NOT 显示或导出其他 MR 的评论。

#### Scenario: 同一分支对的多入口归为同一 MR
- **WHEN** 用户先以 base `origin/master`、head working tree（检出 `feature/x`）添加评论，随后改为选择 `origin/master` 与 `feature/x` 分支 tip，再重启重新打开 working tree 目标
- **THEN** 三个入口加载到同一个 MR 的同一组评论与审阅标记

#### Scenario: base 或 head 固定到分支上的历史提交仍属同一 MR
- **WHEN** 用户以 `origin/master@5b914ab` 固定 base、head 为 `feature/x` 的 working tree 或分支 tip（或固定到该分支上的某个提交）
- **THEN** 所有组合加载同一个 MR 的评论与审阅标记；分支前进后 scope 键保持不变

#### Scenario: 同分支固定提交走 range 键
- **WHEN** 用户运行快捷项 `HEAD~1..HEAD` 或同一分支内固定 base 提交到工作区
- **THEN** scope 键为解析后 commit range（如 `F1..F2` 或 `F1..WT`），不并入 `branch...branch` MR

#### Scenario: working tree 使用 WT 键
- **WHEN** base 无分支名（如 CLI 传入纯 commit hash）且 head 为 working tree，或比较处于 detached HEAD 的 working tree
- **THEN** scope 键以 `..WT` 结尾，不包含 HEAD hash，提交后键不变

#### Scenario: 切换 feature 分支隔离评论
- **WHEN** 用户在 `feature/x` 的 working tree 上添加评论后检出 `feature/y`
- **THEN** 当前 MR 不显示也不导出 `feature/x` 的评论，切回 `feature/x` 时原评论恢复

#### Scenario: 比较模式仍隔离
- **WHEN** 用户在三 dot 模式添加评论后切换到 two-dot 模式
- **THEN** 当前 MR 不显示也不导出 three-dot 的评论，切回 three-dot 时原评论恢复

#### Scenario: 非分支对比较不共享评论
- **WHEN** head 是 detached HEAD 的 working tree，或 base 端没有分支名
- **THEN** 评论按解析后的 commit 对（working tree 用 `WT`）存储，不与同名的分支 MR 混用

### Requirement: 一键导出评论
系统 SHALL 在 diff 页与文件树页提供导出快捷键，把当前比较范围的 open 评论按文件路径及行号排序生成 Markdown 文本（resolved 与 outdated 评论 MUST NOT 出现在导出内容中）：头部 MUST 简洁包含仓库/服务名、完整 scope 键、base 标签、head 标签、比较模式与导出评论数；并 MUST 给出带完整 scope 键的 `diffwalk comment list --scope <key>` 提示行，使接收方无需猜测 `--scope` 参数。评论 MUST 按文件分组，同一文件只出现一次路径标题，每条评论 MUST 包含稳定评论 ID、行号锚点（有新行号给 `new:<n>`，有旧行号给 `old:<n>`；缺失的一侧省略）、评论所针对的代码行原文与评论正文，不重复说明文件路径与多余措辞。导出 MUST 通过 OSC 52 写入系统剪贴板（在 tmux 中 MUST 使用 tmux 可识别的包装序列），并同时把同一文本保存到 `.git/diffwalk/comments.md`；界面 MUST 给出导出评论数与副本路径的可见提示，并在存在跳过评论时以不重叠的三类型口径报告（`(M resolved, K outdated skipped)`，`resolved` 只计非 outdated 的已解决，`outdated` 计全部 outdated）。当前范围没有 open 评论时 MUST NOT 改写剪贴板或副本，并提示没有可导出的 open 评论及跳过的数量。

#### Scenario: 导出未解决评论
- **WHEN** 当前范围有两个文件的 open 评论，用户在 diff 页或文件树页按导出键
- **THEN** 剪贴板收到按路径与行号排序且标题含评论 ID 的 Markdown 文本，`.git/diffwalk/comments.md` 写入相同内容，界面提示导出数量与文件路径

#### Scenario: 导出内容对 LLM 可读
- **WHEN** 导出某条针对修改后第 42 行的 open 评论 `7k2m6qxa`
- **THEN** 文本头部包含 `scope: <完整键>` 与 `list with: diffwalk comment list --scope <完整键>`，并包含仓库名、两端标签、比较模式、文件路径、`### [7k2m6qxa] new:42`、该行代码原文以及完整评论正文

#### Scenario: 发送文本携带 scope
- **WHEN** 用户把评论发送到运行中的 Claude 会话
- **THEN** 发送文本与导出文本使用同一格式，头部包含完整 `scope:` 与 `list with` 行

#### Scenario: 没有未解决评论
- **WHEN** 当前比较范围没有 open 评论时用户按导出键
- **THEN** 系统提示没有可导出的评论，不发送剪贴板序列也不创建副本文件

#### Scenario: 副本写入失败
- **WHEN** 状态目录不可写但用户触发导出
- **THEN** 系统仍尝试写入剪贴板，并在提示中报告副本保存失败及原因
