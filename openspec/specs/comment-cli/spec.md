# comment-cli Specification

## Purpose

定义 `diffwalk comment` 命令行子命令：列出与查看评论线程、回复、解决、重新打开、删除，作者来源规则，范围推导，以及机器可读输出与错误处理。

## Requirements

### Requirement: comment 子命令集
系统 SHALL 提供 `diffwalk comment` 子命令组，至少包含：`list`（列出当前范围或指定范围的评论线程）、`show <id>`（显示单条评论线程的全部消息与状态）、`reply <id>`（向评论线程追加回复）、`resolve <id>`（标记已解决）、`reopen <id>`（重新打开）、`delete <id>`（删除评论线程）。每个修改型子命令 MUST 成功时在标准输出给出简短确认（含评论 ID 与新状态），失败时 MUST 以非零退出码退出并在标准错误输出可读原因；引用不存在的评论 ID、缺少必需参数或身份参数时 MUST 失败且不修改数据库。`diffwalk comment` 无子命令时 MUST 输出用法并退出。

#### Scenario: 回复并解决评论
- **WHEN** agent 在仓库工作树中运行 `diffwalk comment reply 7k2m6qxa --as Claude --message "fixed in a.go"` 与 `diffwalk comment resolve 7k2m6qxa --as Claude`
- **THEN** 两条命令都以退出码 0 结束并输出确认；线程新增一条作者为 `Claude` 的回复消息，评论状态变为已解决并记录解决人 `Claude`

#### Scenario: 未知评论 ID
- **WHEN** 用户运行 `diffwalk comment resolve cdoesnot --as Claude`
- **THEN** 命令以非零退出码结束，标准错误说明评论不存在，数据库无变化

#### Scenario: 保持打开
- **WHEN** agent 处理评论后不调用 resolve 也不调用 reopen
- **THEN** 评论维持原有 open 或 resolved 状态不变，回复消息仍追加到线程

### Requirement: 作者与来源规则
CLI 的所有写入子命令 MUST 要求显式身份参数 `--as <name>`，未提供时 MUST 以非零退出码失败并提示必须指定 `--as`；CLI 写入的作者 MUST 为 `--as` 的值，来源 MUST 记录为 `claude`。TUI 人工写入的作者 MUST 取仓库生效的 git 配置 `user.name`，缺失时依次回退 `user.email` 与 `$USER`，来源 MUST 记录为 `human`。同一评论线程的不同消息与解决状态 MUST 各自记录其写入时的作者与来源。

#### Scenario: CLI 缺少身份被拒绝
- **WHEN** 用户运行 `diffwalk comment reply 7k2m6qxa --message "done"` 且未提供 `--as`
- **THEN** 命令以非零退出码失败并说明需要 `--as <name>`，不写入回复

#### Scenario: agent 身份作为作者
- **WHEN** agent 运行 `diffwalk comment reply 7k2m6qxa --as Claude --message "fixed"`
- **THEN** 该消息的作者为 `Claude`、来源为 `claude`，并在 TUI 卡片与导出文本中显示为 `Claude`

#### Scenario: TUI 人工身份来自 git 配置
- **WHEN** 仓库 git 配置 `user.name` 为 `eilianxiao`，用户在 TUI 创建评论或按回复键追加消息
- **THEN** 消息作者记录为 `eilianxiao`、来源为 `human`

#### Scenario: git 用户缺失时回退
- **WHEN** 仓库与全局 git 配置都没有 `user.name`
- **THEN** TUI 改用 `user.email`，在其也缺失时改用 `$USER` 作为作者，不因缺失而拒绝写入

### Requirement: reply 附带解决状态
`diffwalk comment reply <id>` MUST 接受 `--message <text>`（从 `-` 读取标准输入的多行文本）并可选携带 `--resolve` 或 `--reopen`，在同一事务中追加消息并更新解决状态；`--resolve` 与 `--reopen` 同时出现时 MUST 拒绝并以非零退出码失败。回复消息 MUST 非空（去除首尾空白后不为空），空消息 MUST 拒绝。`resolve` 与 `reopen` 子命令 MUST 幂等记录当前状态与操作者。

#### Scenario: 回复并解决一步完成
- **WHEN** agent 运行 `diffwalk comment reply 7k2m6qxa --as Claude --message "done" --resolve`
- **THEN** 线程追加回复消息，评论变为已解决且解决人为 `Claude`，命令退出码为 0

#### Scenario: 互斥标志
- **WHEN** 用户同时传入 `--resolve` 与 `--reopen`
- **THEN** 命令以非零退出码失败，不追加消息也不改变状态

#### Scenario: 标准输入多行消息
- **WHEN** 用户通过管道把多行文本传给 `diffwalk comment reply 7k2m6qxa --as Claude --message -`
- **THEN** 标准输入全文作为回复正文保存，换行保留

#### Scenario: 空消息拒绝
- **WHEN** `--message` 为空白或标准输入为空
- **THEN** 命令以非零退出码失败，不追加消息

### Requirement: 范围推导与 --scope 覆盖
`diffwalk comment` 的 `list` 默认使用与 TUI 相同的范围身份规则从当前工作树推导当前范围：源端取 `DIFFWALK_BASE`、否则 `AutoBase`，目标端为 working tree，比较模式取 `DIFFWALK_COMPARE`、默认为 two-dot，按 `reviewIdentity` 生成 MR 或 range key。需要操作其他范围时 MUST 支持 `--scope <key>` 显式指定；`--scope` 的 key 形式为 `list/list --json` 所展示的范围键。`--base`、`--target`、`--compare` 标志 MAY 覆盖默认推导，其语义与 TUI 的 ref 选择与比较模式一致。`show`/`reply`/`resolve`/`reopen`/`delete` 通过评论 ID 定位评论，MUST 仅允许操作属于当前仓库的评论，跨仓库或不存在的 ID MUST 以非零退出码失败。

#### Scenario: 默认推导当前 MR 范围
- **WHEN** 用户在检出 `feature/x` 的工作树以相对 `origin/master` 的分支对创建过评论，随后运行 `diffwalk comment list`
- **THEN** 列出的评论与 TUI 在相同工作树与分支对下显示的是同一组评论

#### Scenario: 显式指定范围
- **WHEN** 用户运行 `diffwalk comment list --scope master...feature/y`
- **THEN** 列出 `master...feature/y` 范围的评论，不受当前检出分支影响

#### Scenario: 不能操作其他仓库的评论
- **WHEN** 仓库 B 中运行 `diffwalk comment resolve <仓库 A 的评论 ID> --as Claude`
- **THEN** 命令以非零退出码失败，说明当前仓库不存在该评论，仓库 A 的评论不变

### Requirement: 列表与详情输出
`diffwalk comment list` 默认 MUST 以人类可读格式输出当前范围的评论线程：每条评论一行或多行包含 ID、状态（open/resolved/outdated/active 派生状态与 outdated 标记）、路径与行锚点、作者、正文摘要与回复数量，消息数量 MUST 使用正确的单复数（1 条为 `1 message`，多条为 `N messages`）；`--json` MUST 输出机器可读 JSON 数组，包含每条评论的 ID、路径、旧/新行号、引用、blob、resolved、解决人及来源与时间、作者、来源、创建/更新时间、derived outdated 状态以及全部消息（序号、作者、来源、正文、时间）。`diffwalk comment show <id>` MUST 接受与 `list` 相同的范围标志（`--scope`、`--base`、`--target`、`--compare`）并从当前工作树推导默认范围；它 MUST 输出单条线程的完整消息、状态与范围键，当评论属于用于判定状态的范围时 MUST 报告实际的 `outdated` 派生状态；评论不在该范围或无法判定时 MUST 标记 `outdatedUnknown`（JSON 布尔字段）并保持评论可见；`--json` 输出单个对象。列表与详情 MUST NOT 修改数据库。`diffwalk comment list` MUST 支持 `--status <open|resolved|outdated>` 按评论状态筛选（可重复或逗号分隔多选，状态口径与三类型计数一致：`open` = 未 outdated 且未 resolved，`resolved` = 未 outdated 且已 resolved，`outdated` = 所有 outdated 含已 resolved outdated）；不传 `--status` 时保持列出全部评论；未知状态值 MUST 以退出码 2 失败并给出用法；状态无法判定（范围状态未知）且指定 `--status` 时 MUST 以退出码 1 失败并说明原因；过滤结果为空时人读输出 MUST 输出范围与 `no comments`，JSON 输出 MUST 为空数组。

#### Scenario: 列出线程
- **WHEN** 当前范围有一条含 2 条消息的评论，用户运行 `diffwalk comment list`
- **THEN** 输出包含评论 ID、位置、解决状态、根评论作者、正文与 `2 messages` 的线程摘要

#### Scenario: 单条消息单数文案
- **WHEN** 当前范围有一条只含根消息的评论，用户运行 `diffwalk comment list`
- **THEN** 输出包含 `1 message` 而不是 `1 messages`

#### Scenario: JSON 输出供 agent 解析
- **WHEN** agent 运行 `diffwalk comment list --json`
- **THEN** 标准输出为合法 JSON 数组，每项包含 `id`、`path`、`old`/`new`、`quote`、`blob`、`resolved`、`resolvedBy`、`resolvedSource`、`resolvedAt`、`author`、`source`、`createdAt`、`updatedAt`、`outdated` 与 `messages` 数组（含 `seq`、`author`、`source`、`body`、`createdAt`）

#### Scenario: 查看单条线程
- **WHEN** 用户运行 `diffwalk comment show 7k2m6qxa`
- **THEN** 输出该评论的状态、锚点、解决人、范围键与全部消息及作者

#### Scenario: show JSON 报告真实范围与 outdated
- **WHEN** agent 对当前范围的一条评论运行 `diffwalk comment show 7k2m6qxa --json`，且该评论因目标文件变化而为 outdated
- **THEN** 输出对象包含该评论所属的 `scope` 与 `"outdated": true`，不设置 `outdatedUnknown`

#### Scenario: show 评论不在当前推导范围
- **WHEN** 用户对另一个范围的评论运行 `diffwalk comment show <id> --scope master...feature/other --json`
- **THEN** 输出仍包含该评论与 `scope`，并设置 `"outdatedUnknown": true`

#### Scenario: list 不修改数据库
- **WHEN** 用户只运行 `diffwalk comment list` 或 `show`
- **THEN** 数据库内容不变，不写入任何时间戳或状态

#### Scenario: 按状态筛选评论
- **WHEN** agent 运行 `diffwalk comment list --status open --json`（或 `--status open,outdated`）
- **THEN** 只返回匹配筛选状态类型的评论，JSON 字段与不筛选时一致；未知状态值以退出码 2 失败；过滤后无匹配时 JSON 输出空数组、人读输出范围与 `no comments`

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
