# comment-storage Specification

## Purpose

定义评论与审阅状态的全局 SQLite 持久化存储：数据位置、仓库身份、表结构语义、全局唯一评论 ID、多进程并发读写与 TUI 写前重读。

## Requirements

### Requirement: 全局 SQLite 数据目录
系统 SHALL 把所有评论、回复消息、解决记录与审阅标记持久化到用户全局目录下的单个 SQLite 数据库文件 `$DIFFWALK_HOME/diffwalk.db`，未设置 `DIFFWALK_HOME` 时使用 `~/.diffwalk/diffwalk.db`；目录不存在时 MUST 自动创建。系统 MUST NOT 再把评论或审阅标记写入 `.git/diffwalk/state.json`，也 MUST NOT 读取旧的 JSON 状态文件。数据库不可写或无法打开时 MUST NOT 崩溃或阻塞界面：评论与审阅在当前会话内保持可用，写操作失败需在状态栏或 CLI 错误输出中报告。

#### Scenario: 首次运行创建数据库
- **WHEN** 用户在全新环境启动 TUI 或运行 `diffwalk comment` 命令
- **THEN** 系统在 `$DIFFWALK_HOME/diffwalk.db`（缺省 `~/.diffwalk/diffwalk.db`）创建或打开数据库，不创建 `.git/diffwalk/state.json`

#### Scenario: DIFFWALK_HOME 覆盖位置
- **WHEN** 用户设置 `DIFFWALK_HOME=/custom/dir` 后启动 TUI 或 CLI
- **THEN** 所有读写发生在 `/custom/dir/diffwalk.db`，不触碰默认 `~/.diffwalk/diffwalk.db`

#### Scenario: 数据库不可写仍可用
- **WHEN** 数据库文件所在目录只读导致写入失败
- **THEN** TUI 不崩溃，当前会话内评论与审阅照常工作，写失败在状态栏提示

#### Scenario: 旧 JSON 状态不读取
- **WHEN** 仓库中存在旧的 `.git/diffwalk/state.json`
- **THEN** 系统忽略该文件，不从中恢复评论或审阅标记，也不删除它

### Requirement: 仓库身份与全局隔离
系统 SHALL 用仓库的 git common dir 绝对路径（`git rev-parse --path-format=absolute --git-common-dir`）作为仓库身份键，把不同仓库的评论与审阅标记隔离在同一数据库中；同一仓库的多个 git worktree MUST 共享同一仓库身份与同一组评论。数据库记录仓库的显示名称与工作树根路径用于 CLI 输出与诊断。

#### Scenario: 不同仓库互不可见
- **WHEN** 用户在同一数据库下分别为仓库 A 与仓库 B 添加评论
- **THEN** 在 A 中运行的 TUI 与 CLI 只看到 A 的评论，B 的评论不出现

#### Scenario: 多 worktree 共享评论
- **WHEN** 用户在主工作树添加评论后，在通过 `git worktree add` 创建的另一工作树运行 `diffwalk comment list`
- **THEN** 另一工作树看到同一组评论，因为两处解析出相同的 git common dir

### Requirement: 评论数据模型与线程
数据库 MUST 以评论（线程根）与消息两级存储：每条评论 MUST 有全局唯一 ID、所属仓库与范围键、锚点（文件路径、旧行号、新侧行号、引用原文、锚定侧 blob hash）、当前状态（resolved 布尔）、创建者（作者名与来源）以及创建/更新时间；每条消息 MUST 有评论 ID、序号、作者名、来源、正文与创建时间，序号为 1 的消息是根评论正文，后续消息为回复。线程状态 `resolved` MUST 记录当前解决人作者名、来源与解决时间；重新打开 MUST 清空解决人字段。作者来源 MUST 取值为 `human` 或 `claude`。

#### Scenario: 根评论与回复存储为同一线程
- **WHEN** 用户创建评论 `7k2m6qxa` 后通过 CLI 以 `--as Claude` 回复一条消息
- **THEN** 该评论线程包含 2 条按序号排列的消息：第 1 条为创建者（来源 `human`）的正文，第 2 条为作者 `Claude`（来源 `claude`）的回复

#### Scenario: 解决记录解决人
- **WHEN** 作者 `Claude` 以 `--as Claude` 解决评论 `7k2m6qxa`
- **THEN** 该评论 `resolved` 为真，并记录解决人 `Claude`、来源 `claude` 与解决时间；重新打开后解决人字段清空

#### Scenario: 删除评论级联删除消息
- **WHEN** 用户删除含 3 条消息的评论线程
- **THEN** 该评论及其所有消息一并删除，后续查询不再返回

### Requirement: 全局唯一评论 ID
系统 SHALL 为每条新评论分配数据库中全局唯一且不复用的不透明 ID，格式为 8 位小写 base32 随机串（如 `7k2m6qxa`），在数据库主键唯一约束下生成；ID MUST NOT 带固定前缀，MUST NOT 依赖顺序计数，MUST NOT 因删除或重新挂载而变化。界面与 CLI 展示评论时 MUST 按创建时间与 ID 稳定排序。

#### Scenario: 新评论获得随机 ID
- **WHEN** 用户创建一条新评论
- **THEN** 评论获得形如 `7k2m6qxa` 的 8 位唯一 ID，创建多条评论时 ID 互不相同且不按数字递增

#### Scenario: 删除后 ID 不复用
- **WHEN** 用户创建并删除评论 `7k2m6qxa` 后再创建新评论
- **THEN** 新评论获得不同的 ID，`7k2m6qxa` 不再出现

#### Scenario: 重新挂载 ID 不变
- **WHEN** 用户把 outdated 评论重新挂载到另一代码行
- **THEN** 该评论沿用原 ID，不获得新 ID

### Requirement: 多进程并发读写
数据库 MUST 允许 TUI 与多个 CLI 进程同时打开并读写：每次写操作 MUST 在独立事务内完成，并使用 SQLite 的忙等待与 WAL 模式避免锁冲突失败；一个进程的写入 MUST NOT 覆盖其他进程对同一范围或其他范围的并发写入。数据库写入 MUST NOT 依赖整文件重写。

#### Scenario: TUI 与 CLI 交替写入不丢数据
- **WHEN** TUI 正在运行并创建一条评论，同时 CLI 回复另一条评论并解决第三条
- **THEN** 三项变更全部持久化，任何一方都没有覆盖对方的写入

#### Scenario: 并发写冲突重试
- **WHEN** 两个 CLI 进程同时在同一范围内创建评论
- **THEN** 两次写入都成功，产生两条不同 ID 的评论，没有出现 database locked 失败

### Requirement: TUI 写前重读当前范围
TUI 在每次评论写操作（新建、编辑、回复、解决/重新打开、删除、重新挂载）之前 MUST 从数据库重新读取当前范围的评论与消息，合并外部（CLI）进程的写入后再应用本次修改并写回；TUI 的刷新键 `r`、重新加载变更列表与打开 diff 文件时 MUST 同样从数据库重读当前范围。重读 MUST NOT 丢失本地未保存的 UI 视图片段状态（如折叠偏好），外部新增的评论或回复 MUST 在下次渲染时可见。数据库中已不存在的已加载评论 MUST 从内存移除而不得被重读复活；仅当存储不可用或评论只存在于当前会话且从未持久化时才保留内存状态。

#### Scenario: CLI 回复在 TUI 中立即可见
- **WHEN** TUI 打开某文件的 diff 页，同时 agent 通过 `diffwalk comment reply <id> --as Claude --message ...` 回复其中一条评论，用户在 TUI 按 `r` 或继续操作
- **THEN** TUI 显示该回复消息与作者，原有本地评论不丢失

#### Scenario: TUI 写入保留 CLI 并发修改
- **WHEN** TUI 打开旧评论数据后，CLI 为同一条评论追加回复并解决它，随后用户在 TUI 编辑该评论并保存
- **THEN** TUI 保存前重读到 CLI 的回复与解决状态，保存后线程包含原回复且保持已解决状态，不被 TUI 旧快照覆盖

#### Scenario: 外部删除的评论不复活
- **WHEN** CLI 删除当前范围的一条评论后，用户在 TUI 按 `r` 或执行下一次评论写操作触发重读
- **THEN** 该评论从 TUI 内存中移除并消失，不被重读合并回来

#### Scenario: 存储不可用的会话评论保留
- **WHEN** 评论存储不可用，用户在本次会话中创建或注入了内存评论后触发重读
- **THEN** 这些仅存在于内存的评论被保留，不因重读被清空

### Requirement: 审阅标记存储
审阅标记 MUST 与评论存入同一 SQLite 数据库，按仓库、范围键、文件路径与内容指纹保存；保存/读取审阅标记 MUST 复用既有范围键与指纹语义，写操作与评论写入互不覆盖，并能与其他进程的审阅标记写入并发共存。

#### Scenario: 审阅标记与评论共存
- **WHEN** 用户标记文件已审阅并添加评论，另一进程同时更新审阅标记
- **THEN** 审阅标记与评论都持久化在同一数据库，保存评论不丢失审阅标记，保存审阅标记不丢失评论

### Requirement: 按评论 ID 查询所属范围
存储层 SHALL 支持按评论 ID 查询其所属的范围键，查询 MUST 限定在当前仓库；不存在或属于其他仓库的评论 MUST 返回未找到错误而不泄露其他仓库的信息。

#### Scenario: 查询评论所属范围
- **WHEN** 一条评论存在于仓库 A 的范围 `master...feature/x`
- **THEN** 在仓库 A 中按 ID 查询返回 `master...feature/x`，在仓库 B 中查询返回未找到错误

### Requirement: 范围评论批量读取消息

`LoadComments`（按范围读取全部评论线程）MUST 以常数次 SQL 查询取回该范围全部评论及其消息，MUST NOT 为每条评论单独执行一次消息查询。返回结果的线程排序 MUST 保持按评论创建时间与 ID、消息排序 MUST 保持按序号，且与逐条读取的结果完全一致。

#### Scenario: 多评论线程只执行批量消息查询
- **WHEN** 一个范围存有 N 条带回复的评论线程，TUI 或 CLI 调用范围重读
- **THEN** 读取消息不随 N 线性增加查询次数，返回的每条线程消息内容、顺序与逐条读取一致

#### Scenario: 无消息评论仍保留在线程结果中
- **WHEN** 范围中某条评论没有消息行
- **THEN** 该评论仍出现在返回结果中且消息列表为空，与其他线程的处理一致

### Requirement: 过期注释推导批量读取文件行

过期注释推导 SHALL 以批量方式读取锚定侧文件内容（单次 git 对象读取进程获取多个 rev:path），MUST NOT 按文件/注释逐个启动 git 进程；读取失败或文件不存在的判定 MUST 与逐文件读取一致，空文件 MUST 视为零行。

#### Scenario: 多文件注释一次批量读取
- **WHEN** 当前比较范围内多个文件的注释需要读取锚定侧文件行进行 quote 校验
- **THEN** 读取文件行只启动常数次 git 进程，过期判定结果与逐文件读取一致

#### Scenario: 缺失或空文件语义一致
- **WHEN** 某注释锚定的文件在某侧不存在或为空文件
- **THEN** 不存在按缺失判定过期，空文件按零行判定过期，不中断其他注释的判定

### Requirement: reviewed 标记持久化跳过未变化路径

保存 reviewed 标记 SHALL 只对新增、指纹变化或需要删除的路径执行数据库写操作，MUST NOT 对已保存且指纹未变的 reviewed 路径重复 upsert；保存后该范围的标记集合与指纹 MUST 与输入一致，未提及的其他路径 MUST 保持原样。

#### Scenario: 重复保存只写变化项
- **WHEN** 用户切换一个文件 reviewed 标记而其余已读文件的指纹未变
- **THEN** 保存只写入该变化文件（及必要删除），其余已读标记保持不变且不产生重复写入

#### Scenario: 指纹变化或取消标记仍需更新
- **WHEN** 已读文件的指纹变化或用户取消 reviewed 标记
- **THEN** 对应行的指纹被更新或该行被删除，与旧实现结果一致

### Requirement: 基线提交记录单条幂等写入

记录当前比较范围的基线提交 SHALL 通过单条幂等 upsert 完成，MUST NOT 先读取现有基线再决定是否写入；记录后该 scope 的 `base_commit` MUST 等于传入的非空基线值，传入空值 MUST 不覆盖已有基线。

#### Scenario: 记录基线写入一次往返
- **WHEN** 一次 reload 完成并记录解析出的基线提交
- **THEN** 仅执行一条 upsert 语句，scope 的 base_commit 为传入值

#### Scenario: 空基线不覆盖已有值
- **WHEN** 以空 baseCommit 调用记录基线
- **THEN** 已有 base_commit 保持不变

### Requirement: 评论批量 store 包装

TUI 的 `ReviewStore` SHALL 提供 `SetResolvedMany` 与 `DeleteCommentsMany` 包装，将批量解决与批量删除委托给 store 的单事务实现；store 不可用时 MUST 返回 errStoreUnavailable，由调用方降级为内存更新并提示。

#### Scenario: store 不可用时降级
- **WHEN** store 不可用（db 为 nil）调用 SetResolvedMany/DeleteCommentsMany
- **THEN** 返回 errStoreUnavailable，调用方仍更新内存状态
