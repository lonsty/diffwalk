# Spec Delta

## ADDED Requirements

### Requirement: 审阅（MR）身份
系统 SHALL 为分支对比较建立审阅（MR）身份：当源端是分支引用且目标端是 working tree（检出分支）或分支引用时，评论与审阅标记按 `(比较模式, 源端分支名, 目标分支名)` 归为同一个 MR；同一分支对无论通过 working tree 还是该分支 tip 选择，MUST 落到同一个 MR 并共享评论与审阅标记。目标端为 detached HEAD 的 working tree、源端为固定历史提交、以及比较两个固定提交时 MUST 使用按解析后 commit 计算的稳定 range key，MUST NOT 与任何 MR 共享评论。two-dot 与 three-dot 模式 MUST 各自拥有独立的 MR 评论集。切换检出的 feature 分支或改变分支对 MUST NOT 显示或导出其他 MR 的评论。

#### Scenario: 同一分支对的多入口归为同一 MR
- **WHEN** 用户先以源端 `origin/master`、目标端 working tree（检出 `feature/x`）添加评论，随后改为选择 `origin/master` 与 `feature/x` 分支 tip，再重启重新打开 working tree 目标
- **THEN** 三个入口加载到同一个 MR 的同一组评论与审阅标记

#### Scenario: 切换 feature 分支隔离评论
- **WHEN** 用户在 `feature/x` 的 working tree 上添加评论后检出 `feature/y`
- **THEN** 当前 MR 不显示也不导出 `feature/x` 的评论，切回 `feature/x` 时原评论恢复

#### Scenario: 比较模式仍隔离
- **WHEN** 用户在三 dot 模式添加评论后切换到 two-dot 模式
- **THEN** 当前 MR 不显示也不导出 three-dot 的评论，切回 three-dot 时原评论恢复

#### Scenario: 非分支对比较不共享评论
- **WHEN** 用户把源端固定到历史 commit，或目标端是 detached HEAD 的 working tree
- **THEN** 评论按解析后的 commit 对存储，不与同名的分支 MR 混用

### Requirement: MR 基线追踪与前进提示
系统 SHALL 为每个 MR 记录上次加载时生效的比较基线 commit：two-dot 为源端解析的 commit，three-dot 为源端与目标端的 merge-base。重新加载时若基线 commit 发生变化（例如 fetch 或源端分支前进），MUST 在状态栏给出可见提示，包含旧、新基线短 hash 与被重新校验的评论数量，且 MUST NOT 静默更新记录而不提示。基线未变时 MUST NOT 给出该提示。基线变化时仅锚定侧 blob 发生变化的评论 MUST 被标记为 outdated，锚定侧 blob 未变且引用文本一致的评论 MUST 保持 active。

#### Scenario: 基线前进给出提示
- **WHEN** MR 已记录基线 commit `a1b2c3`，fetch 后源端分支前进到 `d4e5f6`，用户重新加载
- **THEN** 状态栏提示基线已前进（含旧、新短 hash 与重新校验的评论数量），MR 记录更新为新基线，未被源端变化影响的评论保持 active

#### Scenario: 基线未变不提示
- **WHEN** 用户按重新加载且基线 commit 未变化
- **THEN** 不出现基线前进提示

## MODIFIED Requirements

### Requirement: 评论随比较范围持久化
系统 SHALL 把评论保存到仓库 git 目录下的状态存储（`.git/diffwalk/state.json` 的评论区段），按审阅（MR）身份或非分支对比较的稳定 range key 隔离；以相同 MR 或范围重启后 MUST 恢复评论及其稳定 ID；切换源/目标 ref、切换检出分支或切换 two-dot/three-dot 时 MUST NOT 把其他 MR 或范围的评论显示或导出到当前范围。文件内容之后发生变化时评论 MUST 保留（不自动删除），并在重新加载或打开文件时按内容判定为 active 或 outdated。持久化失败 MUST NOT 崩溃或阻塞界面，评论在当前会话内保持可用。

#### Scenario: 重启恢复评论
- **WHEN** 用户添加评论后退出，并以相同分支对与比较模式重启
- **THEN** 该评论及其 ID 恢复，并按当前文件内容判定为 active 或 outdated

#### Scenario: 比较模式隔离
- **WHEN** 用户在 two-dot 模式添加评论后切换到 three-dot 模式
- **THEN** 当前 MR 不显示也不导出 two-dot 的评论，切回 two-dot 时原评论恢复

#### Scenario: 写入失败仍可用
- **WHEN** 状态文件所在目录不可写
- **THEN** 用户仍可在当前会话添加、查看与导出评论，界面不崩溃

### Requirement: 评论 active 与 outdated 状态
系统 SHALL 在加载或刷新评论所在文件时，按当前 MR 的基线侧与目标侧内容核对每条评论：评论锚定的文件与行仍可定位、该行当前完整原文与评论保存的原文一致、且评论锚定侧的 blob hash 与创建时记录一致时 MUST 为 active；锚定侧 blob hash 变化、锚定行原文被改写、锚定行被删除、文件不再参与当前比较或目标文件缺失时 MUST 为 outdated。系统 MUST NOT 自动把 outdated 评论重定位到其他行，MUST NOT 通过模糊匹配推断新的位置。outdated 是加载时按当前内容判定的状态，不是已解决；内容恢复一致且锚定侧 blob 与记录一致后重新加载 MUST 恢复 active。outdated 评论 MUST NOT 作为评论卡片渲染在代码行下方。创建与重新挂载评论时 MUST 记录当时锚定侧文件的 blob hash（新侧评论记目标侧，旧侧评论记基线/源端侧），重新挂载到新行时 MUST 更新为该行所在锚定侧当前的 blob hash。

#### Scenario: 内容未变化保持 active
- **WHEN** 评论保存后重新加载该文件，锚定行原文一致且锚定侧 blob hash 未变
- **THEN** 评论保持 active 并显示在对应代码行下方

#### Scenario: 锚定行被改写或删除变为 outdated
- **WHEN** 评论保存后目标文件中该行被改写或删除，然后重新加载
- **THEN** 评论变为 outdated，不再显示在代码行下方

#### Scenario: 行偏移后不再静默锚错行
- **WHEN** 评论保存后锚定侧文件在评论行上方插入了行，使原锚定行的文本出现在新的行号上，然后重新加载
- **THEN** 该评论锚定侧 blob hash 已变化、判定为 outdated，不静默保持 active 并指向其他行

#### Scenario: 不做自动重定位
- **WHEN** 被评论行的原文在文件其他行出现，但原锚定行的内容已变化
- **THEN** 评论仍为 outdated，不自动挂到其他行

#### Scenario: 重新挂载后记录新 blob
- **WHEN** 用户把一条 outdated 评论重新挂载到当前文件的另一行
- **THEN** 该评论记录目标行锚定侧当前的 blob hash，随后 reload 保持 active

#### Scenario: 内容恢复后恢复 active
- **WHEN** 已变为 outdated 的评论对应行内容再次与保存的原文一致，且锚定侧 blob hash 恢复为创建时记录的值并重新加载
- **THEN** 评论恢复为 active
