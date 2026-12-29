# Spec Delta

## ADDED Requirements

### Requirement: diff 打开复用当前范围 outdated 快照

打开 diff 页 MUST 复用当前范围加载（reload）时已计算的 anchorBlobs 与 outdated 快照，MUST NOT 为打开的单个文件重新扫描整份变更集、重新读取被评论文件或重新执行 `git show` 计算 outdated。快照 MUST 仅在真正覆盖当前范围全部评论时复用；store 不可用或存在未持久化的 session-only 评论时 MUST 退回按需计算，结果 MUST 与快照口径一致。

#### Scenario: 打开文件不重算 outdated
- **WHEN** 变更列表已加载且存在带评论的文件，用户打开其中一个文件
- **THEN** 打开过程不启动读取被评论文件的 git 进程（`show` 次数为 0），且该文件的 outdated 标记与当前范围快照一致

#### Scenario: 外部新增评论在加载后参与判定
- **WHEN** 另一进程通过 CLI 向当前范围新增或修改评论所锚定的文件，随后用户重新加载变更列表并打开文件
- **THEN** 评论按当前基线与 head 内容判定为 active 或 outdated，结果与加载时一致

#### Scenario: session-only 评论仍被重新判定
- **WHEN** 评论存储不可用且内存中存在未持久化的 session-only 评论，其锚定行随后被改写，用户重新打开该文件
- **THEN** 打开过程不复用空快照，该评论仍被按需重新判定并转为 outdated
