## MODIFIED Requirements

### Requirement: 导出 Markdown 领域契约
领域层 MUST 把给定的评论线程集合渲染为按文件路径、行号、评论 ID 排序的 Markdown：头部包含仓库名、base 标签、head 标签、比较模式与评论数；每个文件一个 `## <path>` 标题；每条评论标题为 `### [<id>] new:<n>` 与/或 `old:<n>`；随后引用行（`> <quote>`）与线程全部消息，每条消息标注作者与相对时间或时间戳，根消息与回复按消息序号顺序排列；已解决评论 MUST NOT 出现在输出中。头部之后 MUST 附带简短 CLI 使用提示，列出 `diffwalk comment reply <id> --as <name> --message ... [--resolve]` 与 `diffwalk comment resolve <id> --as <name>`，使收到导出文本的 agent 知道如何回复与解决或保持打开。

#### Scenario: 导出格式稳定
- **WHEN** 领域层渲染包含一条 open 评论的集合
- **THEN** 输出包含头部行 `repo: ... | base: ... | head: ... | compare: ... | comments: 1`、`## <path>`、`### [<id>] new:42`、引用行与作者正文

#### Scenario: 导出格式含线程消息与作者
- **WHEN** 领域层渲染包含一条有根评论（作者 `eilianxiao`）与一条回复（作者 `Claude`）的集合
- **THEN** 输出包含头部行 `repo: ... | base: ... | head: ... | compare: ... | comments: 1`、`## <path>`、`### [<id>] new:42`、引用行、作者 `eilianxiao` 的根评论正文与作者 `Claude` 的回复正文，并包含 `diffwalk comment reply` 与 `diffwalk comment resolve` 用法提示

#### Scenario: 跳过已解决评论
- **WHEN** 集合包含一条 resolved 评论
- **THEN** 输出不包含该评论，评论数只计未解决评论

### Requirement: 评论锚定侧 blob hash
评论领域模型 MUST 包含评论锚定侧的 blob hash 字段，并在持久化中保存与恢复；新侧评论（有 `new` 行号）的 blob hash MUST 对应head 侧文件，旧侧评论（只有 `old` 行号）的 MUST 对应基线/base侧文件。缺少该字段的评论 MUST 视为锚定侧已变化并被判定为 outdated。

#### Scenario: 持久化并恢复 blob hash
- **WHEN** 一条带锚定侧 blob hash 的评论被保存后重新加载
- **THEN** 评论恢复出的 blob hash 与保存前一致

#### Scenario: 缺少 blob hash 的评论为 outdated
- **WHEN** 加载一条没有锚定侧 blob hash 的评论
- **THEN** 该评论判定为 outdated
