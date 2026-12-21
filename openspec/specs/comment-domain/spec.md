# comment-domain Specification

## Purpose

定义评论领域模型的纯逻辑契约：行锚点、评论 ID 规则、三类型计数与格式化、outdated 推导与导出 Markdown 格式；这些规则由不依赖终端界面的领域层实现，界面只消费其结果。

## Requirements

### Requirement: 评论领域逻辑不依赖终端界面
评论领域逻辑（线程模型与锚点字段、消息与作者/来源、评论 ID 校验、三类型计数与格式化、outdated 推导、导出 Markdown 格式）MUST 由不依赖终端界面的领域包实现；其依赖图 MUST NOT 包含终端 UI 库（bubbletea、lipgloss、ansi）；`internal/ui` MUST 通过该领域包完成这些计算，MUST NOT 在 UI 包内保留重复的同类实现。outdated 推导 MUST 同时校验锚定行当前原文与评论保存的原文一致，以及锚定侧文件当前 blob hash 与评论记录的 blob hash 一致。

#### Scenario: 领域包依赖图不含 UI 库
- **WHEN** 检查评论领域包的导入依赖（含传递依赖）
- **THEN** 不包含 `github.com/charmbracelet/bubbletea`、`github.com/charmbracelet/lipgloss` 或 `github.com/charmbracelet/x/ansi`

#### Scenario: 锚定侧 blob 变化判定为 outdated
- **WHEN** 评论锚定行文本仍与保存的引用一致，但锚定侧文件当前 blob hash 与评论记录不同
- **THEN** outdated 推导把该评论标记为 outdated

#### Scenario: 界面行为不因下沉而改变
- **WHEN** 运行评论计数、outdated 模式、导出与持久化测试
- **THEN** 计数、状态推导、导出文本与线程模型行为与线程规格一致

### Requirement: 三类型计数领域契约
领域层 MUST 提供互斥三类型计数：给定文件路径的评论集合与该路径的 outdated 集合，`outdated` 为所有 outdated 评论（无论是否 resolved），`resolved` 为非 outdated 且已 resolved 的评论，`open` 为其余；恒等式 `total = open + resolved + outdated` MUST 成立。格式化 MUST 在所有评论均为 open 时输出 `N comment(s)`，否则输出 `N comment(s) (X open, Y resolved, Z outdated)` 并省略为零的类型；无评论时输出空串。

#### Scenario: 三类型归类与恒等
- **WHEN** 某文件有 2 条 open、1 条非 outdated resolved、1 条已解决 outdated 与 1 条未解决 outdated
- **THEN** 领域计数为 open=2、resolved=1、outdated=2，总数 5 等于三者之和

#### Scenario: 格式化零项省略
- **WHEN** 计数为 open=0、resolved=0、outdated=2
- **THEN** 格式化为 `2 comments (2 outdated)`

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
评论领域模型 MUST 包含评论锚定侧的 blob hash 字段，并在持久化中保存与恢复；新侧评论（有 `new` 行号）的 blob hash MUST 对应 head 侧文件，旧侧评论（只有 `old` 行号）的 MUST 对应基线/base 侧文件。缺少该字段的评论 MUST 视为锚定侧已变化并被判定为 outdated。

#### Scenario: 持久化并恢复 blob hash
- **WHEN** 一条带锚定侧 blob hash 的评论被保存后重新加载
- **THEN** 评论恢复出的 blob hash 与保存前一致

#### Scenario: 缺少 blob hash 的评论为 outdated
- **WHEN** 加载一条没有锚定侧 blob hash 的评论
- **THEN** 该评论判定为 outdated
