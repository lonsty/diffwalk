# git-change-list Specification

## Purpose

获取并规范化一次审阅所比较的变更集合：解析比较两端与比较模式、列出带状态与统计的文件，并按可配置的忽略规则归类低关注文件。它是所有页面共享的数据来源，必须以 git 数据而非本地文件系统状态为准。

## Requirements

### Requirement: 比较范围解析
系统 SHALL 支持两种比较模式并默认使用 two-dot：two-dot 直接比较源端与目标端（即 `git diff source target`；目标端为 working tree 时比较源端与工作区）；three-dot 先用 `git merge-base` 找到分叉点，再比较分叉点与目标端，使分叉点之后的源端提交不进入结果。当两段历史没有共同祖先时，系统 MUST 在 three-dot 模式下回退到源端自身作为比较起点，而不是报错终止。目标端为 working tree 时，未跟踪文件 MUST 计入变更集合且状态为未跟踪 `Untracked`（显示 `?`）；比较两个 ref 时未跟踪文件 MUST 被排除。比较模式 MUST 可通过启动参数、环境变量或界面快捷键选择。

#### Scenario: 比较两个分支
- **WHEN** 用户选择源端 `origin/master` 与目标端 `feature/x` 并处于 three-dot 模式
- **THEN** 系统先求 `origin/master` 与 `feature/x` 的 merge-base，再比较 merge-base 与 `feature/x`，`origin/master` 在分叉后新增的提交不出现在结果中

#### Scenario: 默认 two-dot 直接比较
- **WHEN** 用户以默认模式选择源端 `source` 与目标端 `target`
- **THEN** 系统直接比较 `source` 与 `target`，两端内容相同的文件相互抵消，源端独有的改动以反向差异出现

#### Scenario: 目标为 working tree
- **WHEN** 目标端为 working tree 且仓库存在未跟踪文件
- **THEN** 未跟踪文件以 `Untracked`（显示 `?`）状态出现，已跟踪文件的未提交修改也出现在结果中

#### Scenario: 无共同祖先
- **WHEN** 两个 ref 属于无关历史
- **THEN** three-dot 模式下系统以源端 ref 自身作为比较起点，返回完整变更列表而不报错

#### Scenario: 比较两个 ref 时忽略未跟踪文件
- **WHEN** 源端与目标端都是 ref，且工作区存在未跟踪文件
- **THEN** 未跟踪文件不出现在变更列表中

### Requirement: 变更状态判定
系统 SHALL 从 git 的 `diff` 状态输出与未跟踪文件列表中判定每个文件的状态：新增 `A`、修改 `M`、删除 `D`、重命名 `R`、未跟踪 `?`（`Untracked`，仅目标为 working tree 时存在）。状态 MUST 反映两端内容而非当前工作区的文件是否存在；未跟踪文件 MUST NOT 与已跟踪新增 `A` 混同；重命名的文件 MUST 同时记录旧路径与新路径。二进制文件的增删行数 MUST 标记为二进制而非数字统计。路径 MUST 以 UTF-8 原样呈现（包括非 ASCII 与含空格、制表符的路径）。

#### Scenario: 目标 ref 中已删除的文件
- **WHEN** 比较两个 ref，某文件在目标 ref 中不存在
- **THEN** 其状态为 `D`，即使该文件仍存在于当前工作区

#### Scenario: 重命名文件
- **WHEN** 目标相对源端重命名了某文件
- **THEN** 该条目状态为 `R` 并携带旧路径，列表中只出现一条记录而不是一条删除加一条新增

#### Scenario: 非 ASCII 与特殊字符路径
- **WHEN** 仓库包含中文路径或含制表符的路径
- **THEN** 路径以原样 UTF-8 输出，解析不因路径中的分隔符而错列

#### Scenario: 二进制文件
- **WHEN** 变更包含二进制文件
- **THEN** 该条目被标记为二进制，不显示增删行数

#### Scenario: 未跟踪文件独立状态
- **WHEN** 目标为 working tree 且存在未跟踪文件，同时另有已跟踪新增文件
- **THEN** 未跟踪文件状态为 `?`（`Untracked`），已跟踪新增文件状态为 `A`，两者不同

### Requirement: 单次 git 调用获取元数据
系统 SHALL 在一次 git 调用中取得变更列表的统计与状态信息，而不是对同一范围重复调用 git 获取同类数据。解析 MUST 使用以 NUL 分隔的输出，以便安全处理任意合法路径。

#### Scenario: 同一范围只解析一次
- **WHEN** 刷新变更列表
- **THEN** 系统对同一比较范围只发起一次批量 diff 元数据调用即可得到路径、状态与增删行数

### Requirement: 低关注文件归类
系统 SHALL 把锁文件、生成代码与测试文件等对主逻辑影响较小的文件标记为低关注文件，返回仍包含这些条目的完整列表，由界面层决定是否显示。判定规则 MUST 来自可配置的忽略规则（内置默认规则或用户全局配置文件），而不再固定写在代码中；规则语法与配置位置见 ignore-config 能力。

#### Scenario: 识别生成文件
- **WHEN** 变更列表包含 `go.sum`、`foo.pb.go` 或 `foo_test.go`，且使用内置默认规则
- **THEN** 这些条目带有低关注标记，且仍出现在数据层返回列表中

#### Scenario: 使用用户配置的规则
- **WHEN** 用户全局忽略配置文件存在并定义了自定义规则
- **THEN** 变更列表按用户规则标记低关注条目，而不是内置默认规则

### Requirement: 文件 diff 获取
系统 SHALL 按指定文件与比较范围生成统一 diff 内容：默认只包含变更 hunk（前后三行上下文），请求整文件时包含完整文件；未跟踪文件 MUST 与空文件比较生成新增 diff；重命名文件 MUST 按新路径或重命名范围生成 diff。

#### Scenario: 获取变更 hunk
- **WHEN** 请求某已跟踪文件的默认 diff
- **THEN** 返回该文件在比较范围内的统一 diff，上下文为三行

#### Scenario: 获取整文件
- **WHEN** 请求某文件的整文件 diff
- **THEN** 返回包含完整文件上下文的统一 diff

#### Scenario: 未跟踪文件
- **WHEN** 请求一个未跟踪文件（目标为 working tree）的 diff
- **THEN** 返回相对空文件的新增 diff

### Requirement: 仓库发现
系统 SHALL 提供一个仓库发现操作：给定一个起始目录，向下查找 git 仓库，最多两层 group（仓库相对起始目录深度不超过 3），遇到仓库后不再深入其内部；跳过隐藏目录与常见依赖/构建目录；返回每个仓库的绝对路径与相对起始目录的显示路径，并按路径排序。该操作 MUST 在无法访问的目录上容错，不中断扫描。

#### Scenario: 发现多层目录中的仓库
- **WHEN** 起始目录下存在 `go/iseed/.git` 与 `mine/diffwalk/.git`
- **THEN** 返回这两个仓库，且相对路径分别为 `go/iseed` 与 `mine/diffwalk`

#### Scenario: 深度上限
- **WHEN** 仓库位于起始目录之下超过两层 group 的目录
- **THEN** 该仓库不被返回

#### Scenario: 跳过依赖与隐藏目录
- **WHEN** 起始目录下有 `.cache/repo/.git` 与 `node_modules/x/.git`
- **THEN** 这些仓库不被返回

### Requirement: 仓库状态摘要读取
系统 SHALL 读取单个仓库的状态摘要，使用机器可读输出（`git status --porcelain=v2 --branch -z` 或等效命令），返回：当前分支（或 detached 标记与短 hash）、是否有可提交的工作区变更、是否有未跟踪文件、是否有暂存变更、领先与落后上游的提交数、是否尚无提交。缺少上游或没有任何提交的仓库 MUST 正常返回而不报错。

#### Scenario: 提取领先与落后
- **WHEN** 仓库当前分支有上游且 `# branch.ab +2 -1` 存在
- **THEN** 状态摘要包含 ahead=2、behind=1

#### Scenario: 无上游与空仓库
- **WHEN** 仓库尚无任何提交或当前分支无上游
- **THEN** 状态摘要正常返回（空仓库带专门标记，无上游的领先/落后为 0），读取不报错

### Requirement: 显式非交互 fetch
系统 SHALL 提供一个显式触发的非交互 `git fetch --all` 操作，仅在用户明确请求时调用，启动与普通重载 MUST NOT 自动执行；执行 MUST 非交互（`GIT_TERMINAL_PROMPT=0`，禁止凭证/SSH 交互提示）并带超时，超时 MUST 返回错误而不是无限等待。fetch 成功 MUST 更新远端跟踪引用以供后续 ref/HEAD 查询使用，但 MUST NOT 修改工作区文件或本地分支；失败/无远端/超时 MUST 返回可显示的错误信息而不是 panic。

#### Scenario: 显式触发并更新远端引用
- **WHEN** 远端有新提交，用户触发 fetch
- **THEN** 命令以非交互方式执行并成功返回，之后读取 `origin/<branch>` 得到新提交

#### Scenario: 远端不可达
- **WHEN** 远端不可达或仓库没有远端
- **THEN** 操作在超时/失败后返回错误信息，不阻塞也不崩溃

#### Scenario: 不自动执行
- **WHEN** 仓库启动、加载变更列表或普通重载
- **THEN** 不调用 fetch，不产生网络访问

### Requirement: 提交列表分页读取
系统 SHALL 提供按偏移分页读取某 ref 可达提交的操作：给定 ref、跳过的提交数与页大小，返回该页最新的提交条目（短 hash、完整 hash、相对时间、作者、主题），页大小不足时表示已到历史末尾。该操作 MUST NOT 有固定上限，并 MUST 提供不分页的便捷包装供现有调用使用。

#### Scenario: 读取第二页提交
- **WHEN** 对某分支以跳过 80、页大小 80 读取提交
- **THEN** 返回第 81–160 条提交，顺序与完整历史一致

#### Scenario: 历史末尾短页
- **WHEN** 请求偏移超过或接近历史末尾
- **THEN** 返回剩余提交（可能为空或短于页大小），不报错

### Requirement: commit 范围解析与空树/第一父规则
系统 SHALL 支持把单个 commit 或连续 commit 区间解析为比较范围：单 commit 的比较基线为其第一父提交（`commit^1`），连续区间 `oldest..newest` 的基线为 `oldest` 的第一父提交；根提交没有父提交时 MUST 使用 git 空树对象作为基线；merge commit MUST 使用其第一父提交。比较 MUST 按两端的树直接 diff（two-dot），MUST NOT 应用 three-dot 的 merge-base 逻辑。仅含 `Commit` 的 ref MUST 把该 commit 作为其 rev 解析，不得当作 working tree。

#### Scenario: 单 commit 范围
- **WHEN** 对非根 commit 解析单 commit 范围
- **THEN** 基线为该 commit 的第一父，head 为该 commit 本身，计数为 1

#### Scenario: 根提交范围
- **WHEN** 对仓库根 commit 解析单 commit 范围
- **THEN** 基线为空树对象，head 与变更列表为该 commit 相对空树的全部新增文件

#### Scenario: 连续 commit 区间
- **WHEN** 解析 `oldest..newest` 连续区间
- **THEN** 基线为 `oldest` 的第一父，head 为 `newest`，文件列表为该区间内所有提交的合并变更

#### Scenario: 仅 commit 的 ref 作为比较端
- **WHEN** 比较端是只携带完整 commit hash 的 ref
- **THEN** 差异读取使用该 commit 的树，而不是工作区

#### Scenario: merge commit 取第一父
- **WHEN** 解析的 commit 是 merge commit
- **THEN** 基线为其第一父提交
