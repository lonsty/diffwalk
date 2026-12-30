# git-change-list Specification

## Purpose

获取并规范化一次审阅所比较的变更集合：解析比较两端与比较模式、列出带状态与统计的文件，并按可配置的忽略规则归类低关注文件。它是所有页面共享的数据来源，必须以 git 数据而非本地文件系统状态为准。

## Requirements

### Requirement: 比较范围解析
系统 SHALL 支持两种比较模式并默认使用 two-dot：two-dot 直接比较 base 与 head（即 `git diff base head`；head 为 working tree 时比较 base 与工作区）；three-dot 先用 `git merge-base` 找到分叉点，再比较分叉点与 head，使分叉点之后的 base 提交不进入结果。当两段历史没有共同祖先时，系统 MUST 在 three-dot 模式下回退到 base 自身作为比较起点，而不是报错终止。head 为 working tree 时，未跟踪文件 MUST 计入变更集合且状态为未跟踪 `Untracked`（显示 `?`）；比较两个 ref 时未跟踪文件 MUST 被排除。比较模式 MUST 可通过启动参数、环境变量或界面快捷键选择。

#### Scenario: 比较两个分支
- **WHEN** 用户选择 base `origin/master` 与 head `feature/x` 并处于 three-dot 模式
- **THEN** 系统先求 `origin/master` 与 `feature/x` 的 merge-base，再比较 merge-base 与 `feature/x`，`origin/master` 在分叉后新增的提交不出现在结果中

#### Scenario: 默认 two-dot 直接比较
- **WHEN** 用户以默认模式选择 base `b0` 与 head `h0`
- **THEN** 系统直接比较 `b0` 与 `h0`，两端内容相同的文件相互抵消，base 独有的改动以反向差异出现

#### Scenario: head 为 working tree
- **WHEN** head 为 working tree 且仓库存在未跟踪文件
- **THEN** 未跟踪文件以 `Untracked`（显示 `?`）状态出现，已跟踪文件的未提交修改也出现在结果中

#### Scenario: 无共同祖先
- **WHEN** 两个 ref 属于无关历史
- **THEN** three-dot 模式下系统以 base ref 自身作为比较起点，返回完整变更列表而不报错

#### Scenario: 比较两个 ref 时忽略未跟踪文件
- **WHEN** base 与 head 都是 ref，且工作区存在未跟踪文件
- **THEN** 未跟踪文件不出现在变更列表中

### Requirement: 变更状态判定
系统 SHALL 从 git 的 `diff` 状态输出与未跟踪文件列表中判定每个文件的状态：新增 `A`、修改 `M`、删除 `D`、重命名 `R`、未跟踪 `?`（`Untracked`，仅 head 为 working tree 时存在）。状态 MUST 反映两端内容而非当前工作区的文件是否存在；未跟踪文件 MUST NOT 与已跟踪新增 `A` 混同；重命名的文件 MUST 同时记录旧路径与新路径。二进制文件的增删行数 MUST 标记为二进制而非数字统计。路径 MUST 以 UTF-8 原样呈现（包括非 ASCII 与含空格、制表符的路径）。

#### Scenario: head ref 中已删除的文件
- **WHEN** 比较两个 ref，某文件在 head ref 中不存在
- **THEN** 其状态为 `D`，即使该文件仍存在于当前工作区

#### Scenario: 重命名文件
- **WHEN** head 相对 base 重命名了某文件
- **THEN** 该条目状态为 `R` 并携带旧路径，列表中只出现一条记录而不是一条删除加一条新增

#### Scenario: 非 ASCII 与特殊字符路径
- **WHEN** 仓库包含中文路径或含制表符的路径
- **THEN** 路径以原样 UTF-8 输出，解析不因路径中的分隔符而错列

#### Scenario: 二进制文件
- **WHEN** 变更包含二进制文件
- **THEN** 该条目被标记为二进制，不显示增删行数

#### Scenario: 未跟踪文件独立状态
- **WHEN** head 为 working tree 且存在未跟踪文件，同时另有已跟踪新增文件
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
- **WHEN** 请求一个未跟踪文件（head 为 working tree）的 diff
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

### Requirement: 提交列表按页读取
系统 SHALL 提供按页读取提交历史的能力：给定 ref、已跳过的 commit 数与请求条数，返回该范围外的后续提交，并支持从第 0 条开始分页读取整段历史，MUST NOT 施加固定条数上限。

#### Scenario: 跳过并限制读取
- **WHEN** 以 skip=2、n=2 读取某分支的提交
- **THEN** 返回该分支第 3、4 新的提交（按时间从新到旧），不含前两条

#### Scenario: 超出历史尾部
- **WHEN** 请求的 skip 大于等于该分支的提交总数
- **THEN** 返回空列表，表示历史已耗尽

### Requirement: 变更列表单次 diff 调用读取状态与行数

变更列表枚举 SHALL 用单次 `git diff --raw --numstat` 调用同时读取每个变更文件的状态（含重命名）与增删行数，MUST NOT 为相同范围重复启动独立的 name-status 与 numstat 进程；解析异常时 MUST 回退使结果与逐项调用一致。

#### Scenario: 一次调用返回状态与行数
- **WHEN** 比较范围内有新增、修改、删除、重命名与二进制文件
- **THEN** 每个文件的状态、OldPath、Added、Deleted、IsBinary 与逐项调用结果一致，且枚举只启动一次状态/行数 diff 进程

#### Scenario: 解析失败回退
- **WHEN** 合并输出的格式无法解析出预期记录
- **THEN** 枚举回退到分别读取 name-status 与 numstat，结果保持一致

### Requirement: 忽略规则匹配预编译常见模式

低关注忽略规则匹配 SHALL 在解析时为字面量及仅含 `*` 前缀/后缀/包裹的简单模式预编译匹配方式，匹配路径段时 MUST NOT 对这些模式调用通用 glob 解析；匹配结果 MUST 与通用 glob（`path.Match`）一致，其余含 `?`、`[`、`]`、`\` 或 `**` 的模式 MUST 保持原有匹配语义。

#### Scenario: 字面量与前后缀通配快速匹配
- **WHEN** 规则包含 `*.sum`、`*_test.go`、`go.sum` 等简单模式并匹配路径
- **THEN** 匹配结果与 `path.Match` 一致，且不逐次执行 glob 解析

#### Scenario: 复杂模式保持原语义
- **WHEN** 规则包含 `?`、字符类 `[...]`、转义或 `**` 跨目录通配
- **THEN** 匹配结果与原实现一致

### Requirement: reload 与 quick pick 刷新消除重复 git 解析

一次变更列表 reload 与 quick pick 刷新 SHALL 复用已取得的 HEAD 分支名、短哈希与同一 rev/merge-base 的解析结果，MUST NOT 对同一 ref 或 HEAD 在同一轮刷新中重复启动 git 进程；解析结果、MR/range 身份、quick pick 条目与活跃项 MUST 与旧实现一致。

#### Scenario: 同一 reload 内 HEAD 分支只查询一次
- **WHEN** 执行一次 `New` 或 `Reload` 的完整 reload 流程
- **THEN** 同一轮中 `git rev-parse --abbrev-ref HEAD` 最多启动一次，reload 与 quick pick 刷新得到相同的分支名

#### Scenario: HEAD 短哈希与 rev 解析复用
- **WHEN** 快速选择或 ref 解析需要 HEAD 的短哈希或同一 rev 的提交哈希
- **THEN** 复用 HEAD 快照与同一轮解析缓存中的结果，不重复执行 `rev-parse`

#### Scenario: three-dot 基线只计算一次 merge-base
- **WHEN** 比较模式为 three-dot 且 reload 计算变更列表与基线提交
- **THEN** 同一轮只执行一次 `git merge-base`，变更列表与基线提交使用同一结果

### Requirement: 文件树构建不分配路径片段与目录路径串

文件树构建（`diff.BuildTree`）SHALL 通过扫描原路径中的 `/` 位置切出各段名与前缀目录路径，MUST NOT 用 `strings.Split` 分配每文件的片段切片，也 MUST NOT 用 `strings.Join` 为每层目录拼接路径串；生成的树节点（名称、路径、父子关系、目录优先与名称排序）以及 `Annotate` 计数 MUST 与旧实现逐文件一致。

#### Scenario: 嵌套路径与边界路径树结构一致
- **WHEN** 输入包含普通嵌套路径、单层文件、以 `/` 开头或含连续 `//` 的路径以及空路径
- **THEN** 生成的树节点名称、路径、层级顺序与计数与旧的 Split/Join 实现完全一致

### Requirement: 树重建剪枝缓存的基础文件树骨架

文件树重建（`rebuild`）在 `m.files` 路径集合未变化时 SHALL 从缓存的基础树按当前可见性条件剪枝（复用文件节点、仅新建可见目录节点），MUST NOT 每次重新 `diff.BuildTree` 为全部文件分配节点并排序；`m.files` 被替换（reload）或路径集合变化时 MUST 重建基础树。剪枝后的树节点（名称、路径、父子关系、顺序）、目录 `Files`/`Reviewed` 计数、`rows` 与输出 MUST 与从 `visible` 重新 `diff.BuildTree` 的结果完全一致。

#### Scenario: 过滤与已读切换结果与全量建树一致
- **WHEN** 在 `showAll`、路径过滤、已读过滤多种组合下重建树，以及 reload 替换文件列表
- **THEN** 树结构签名、目录计数与可见行与全量 `BuildTree` 一致

### Requirement: 忽略空白差异的文件列表与文件 diff 读取
git 层 SHALL 提供忽略全部空白差异（`git diff -w`）的读取选项：在忽略空白模式下，变更列表 MUST 只列出存在非空白差异的文件（纯空白/缩进改动的文件不列出，未跟踪文件仍按既有规则列出），文件 diff MUST 通过 `git diff -w` 生成（含整文件上下文与未跟踪文件路径），且原有不忽略空白的默认行为 MUST 完全保持不变。

#### Scenario: 忽略空白的文件列表
- **WHEN** 一次改动同时包含纯缩进变更的文件与实质变更的文件，并以忽略空白模式读取变更列表
- **THEN** 只列出实质变更的文件，默认模式仍列出两个文件

#### Scenario: 忽略空白的文件 diff
- **WHEN** 以忽略空白模式读取纯空白变更文件的 diff
- **THEN** 输出不含该空白差异的改动行；实质变更文件的 diff 正常包含改动行

### Requirement: 文件树可按改动量与状态排序
diff 层 SHALL 提供文件树排序：在保留“目录优先”层级结构的前提下，同层文件可按名称（默认，保持 BuildTree 原序）、改动量（`Added+Deleted` 降序，平局名称升序）或状态（Added、Modified、Deleted、Renamed、Untracked 固定序，平局名称升序）排序；目录之间仍按名称升序。排序 MUST NOT 修改输入节点切片或共享的基础树节点，排序后的树经 PruneTree 过滤后 MUST 保持同一顺序。

#### Scenario: 改动量排序
- **WHEN** 同目录下文件改动量为 3、10、10（后两者名称 b.go、a.go），按改动量排序
- **THEN** 顺序为 10(a.go)、10(b.go)、3

#### Scenario: 状态排序与目录优先
- **WHEN** 同层同时有目录与文件并按状态排序
- **THEN** 目录仍排在文件之前，文件按 A、M、D、R、? 顺序，平局按名称
