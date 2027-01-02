# review-state Specification

## Purpose

记录每个变更文件在一次审阅中的已读状态，并在进程重启后恢复该状态；当文件内容发生变化时，旧的审阅标记自动失效，避免把已改动的文件误判为已读。

## Requirements

### Requirement: 会话内审阅标记
系统 SHALL 在会话内维护每个文件的审阅标记：打开 diff 页面时用户尚未标记的文件 MUST 被标记为已审阅，用户可以用切换键显式标记或取消标记；目录或文件树 MUST 实时反映审阅计数，重新加载变更列表时 MUST 保留内容未变化的文件的审阅标记，内容已变化的文件 MUST 转为未审阅。

#### Scenario: 打开文件即标记
- **WHEN** 用户打开一个未标记文件的 diff
- **THEN** 该文件变为已审阅，目录计数随之更新

#### Scenario: 显式切换
- **WHEN** 用户对文件按下切换审阅键
- **THEN** 该文件在已审阅与未审阅之间切换

#### Scenario: 重新加载保留标记
- **WHEN** 用户重新加载变更列表且文件内容未变化
- **THEN** 仍存在的文件保持原有审阅标记

#### Scenario: 重新加载失效已改文件
- **WHEN** 用户重新加载变更列表且某个已审阅文件的内容已变化
- **THEN** 该文件不再显示为已审阅

### Requirement: 审阅状态持久化
系统 SHALL 将审阅标记与行内评论线程写入全局 SQLite 数据库中的对应仓库条目（见 `comment-storage`），不污染工作区、不进入版本控制，并按审阅（MR）身份或非分支对比较的稳定 range key 隔离；携带该条目的生效比较基线 commit 与该文件相对比较两端的内容指纹。启动时 MUST 恢复与当前 MR 或范围匹配且内容指纹一致的审阅标记；MR、范围或文件内容变化时，对应审阅标记 MUST 视为未审阅。行内评论 MUST 按相同的 MR 身份或范围恢复，但文件内容之后变化时评论 MUST 保留并按锚定侧 blob hash 与原文判定 active/outdated。two-dot 与 three-dot 模式 MUST 各自拥有独立条目，互不影响。内容指纹 MUST 在加载变更列表时批量获取并缓存；标记、取消标记与打开文件自动标记 MUST 只重新计算本次变化文件的指纹（与已阅文件总数无关），保存状态时其余已阅文件 MUST 复用缓存指纹，MUST NOT 为每个已阅文件重新启动 git 进程。持久化失败 MUST NOT 崩溃或阻塞界面，审阅标记与评论在当前会话内照常可用。

#### Scenario: 重启恢复
- **WHEN** 用户标记若干文件并添加评论后退出，随后以相同分支对与比较模式重启
- **THEN** 这些文件的审阅标记与评论被恢复

#### Scenario: 文件内容变化后失效
- **WHEN** 已标记的文件在 base 或 head 内容发生变化，随后重新打开
- **THEN** 该文件的审阅标记不再显示为已审阅，但已添加的评论仍保留

#### Scenario: 比较范围变化
- **WHEN** 用户改选了 base 或 head ref，使分支对发生变化
- **THEN** 旧 MR 的标记与评论不套用到新 MR

#### Scenario: 比较模式隔离
- **WHEN** 用户在 two-dot 模式下标记文件并添加评论后切换到 three-dot 模式
- **THEN** 两种模式的审阅标记与评论互不影响，切回原模式时原标记与评论仍可恢复

#### Scenario: 持久化失败不影响审阅
- **WHEN** 数据库无法写入（例如数据目录只读）
- **THEN** 审阅标记与评论在当前会话内照常工作，导出仍尝试写入剪贴板并提示副本保存失败，系统不崩溃且不阻塞界面

#### Scenario: 标记与打开文件不逐文件重算指纹
- **WHEN** 变更集有 N 个已审阅文件，用户再次切换某个文件的审阅标记或打开一个未标记文件
- **THEN** 保存状态时不再为每个已阅文件启动 git 进程，审阅标记与指纹失效结果与逐文件计算时一致

### Requirement: 状态存储隔离
系统 SHALL 把状态数据库放在用户全局目录（`$DIFFWALK_HOME/diffwalk.db`，缺省 `~/.diffwalk/diffwalk.db`），使工作区保持干净；即使从子目录启动，仓库身份键与范围键 MUST 一致。审阅标记与行内评论 MUST 存储在同一数据库中相互独立的表或记录集合，互不覆盖，且评论导出副本 MUST 位于仓库 git 目录内（`.git/diffwalk/comments.md`）而不写入工作区。

#### Scenario: 从子目录启动
- **WHEN** 用户从仓库子目录启动并标记文件或添加评论
- **THEN** 数据仍写入同一全局数据库的同一仓库条目，且与从根目录启动时使用相同仓库键与范围键

#### Scenario: 标记与评论共存
- **WHEN** 用户在审阅文件时标记已读并添加评论
- **THEN** 数据库同时保留审阅标记与评论，保存评论不丢失审阅标记，保存审阅标记不丢失评论，导出副本位于 `.git/diffwalk/` 内

### Requirement: 重新加载按内容指纹校验审阅标记
系统 SHALL 在重新加载变更列表（含 `r` 重载、`R` fetch 后重载、切换 ref 或比较模式后的加载）时重新校验已审阅标记：仅当当前 MR 或范围未变且该文件当前 base/head 内容指纹与记录一致时，已审阅标记 MUST 保留；内容指纹发生变化时该文件 MUST 转为未审阅并移出已审阅集合；MR、范围或比较模式发生变化时 MUST NOT 携带旧条目的已审阅标记，仅按新条目持久化的标记与指纹恢复。diff 页刷新或重新打开文件时，若该文件内容指纹已变化且此前已审阅，MUST 转为未审阅并持久化，并在状态栏给出可见提示；内容未变时保持已审阅。内容指纹 MUST 批量获取并复用，重新加载 MUST NOT 为每个已阅文件单独启动 git 进程。

#### Scenario: 修改已审阅文件后重载
- **WHEN** 用户已将某文件标记为已审阅，随后该文件在 base 或 head 内容发生变化，用户按 `r` 重新加载变更列表
- **THEN** 该文件变为未审阅，树页与目录计数随之更新

#### Scenario: 未修改文件重载保持已审阅
- **WHEN** 已审阅文件内容没有变化，用户按 `r` 重新加载
- **THEN** 该文件仍显示为已审阅

#### Scenario: 切换比较范围或模式
- **WHEN** 用户已审阅某些文件后切换 base/head ref 使分支对变化，或切换 two-dot/three-dot 模式
- **THEN** 旧条目的已审阅标记不带入新条目，新条目按自身持久化标记与内容指纹恢复

#### Scenario: diff 页刷新当前文件
- **WHEN** 用户在 diff 页按 `r` 刷新当前文件，而该文件内容自审阅后已变化
- **THEN** 该文件转为未审阅并持久化，状态栏提示审阅状态已失效

#### Scenario: 重新加载不逐文件重算指纹
- **WHEN** 变更集有 N 个文件，用户重新加载变更列表
- **THEN** 指纹按批获取，不出现按文件逐个启动的 git 进程

### Requirement: MR 身份与基线元数据存储
系统 SHALL 在全局 SQLite 数据库中按仓库为每个审阅（MR）身份或范围 key 保存独立条目：MR 身份只由 `(比较模式, base 分支名, head 分支名)` 决定，仅当两端是不同分支时成立，不随 base/head 固定 commit 或分支前进而改变；其余比较（同分支含 `HEAD~n..HEAD`、base 无分支名、detached HEAD working tree）使用按解析后 commit 计算的 range key，working tree 端的键 MUST 为 `WT`。条目 MUST 包含上次加载时生效的比较基线 commit，以及该条目的审阅标记与评论。更新任一条目 MUST NOT 覆盖其他条目的数据；数据库写入失败 MUST NOT 崩溃或阻塞界面。

#### Scenario: 多个 MR 共存
- **WHEN** 用户在 `feature/x` 与 `feature/y` 两个 feature 分支分别相对于同一 base 添加评论与审阅标记
- **THEN** 数据库同时保留两个 MR 条目，各自包含评论、审阅标记与基线 commit，互不覆盖

#### Scenario: 基线 commit 随条目持久化
- **WHEN** 用户加载一个 MR 并保存评论后退出，再重新启动
- **THEN** 该 MR 条目的基线 commit 与上次加载时一致，无需提示基线前进

#### Scenario: 固定 commit 的选择不改变条目身份
- **WHEN** 用户先把 base 固定到 `origin/master` 的某个历史提交再改回分支 tip（或反之）
- **THEN** 评论与审阅标记仍属于同一 MR 条目，基线 commit 随当前解析结果更新，不产生按提交 hash 分裂的 range 条目

#### Scenario: WT 条目跨提交稳定
- **WHEN** 同一 base 与 working tree 的比较在 HEAD 新增提交后重新加载
- **THEN** 条目仍使用 `..WT` 键，不因提交创建新的 range scope 条目

### Requirement: diffwalk mark list 列出范围变更的审阅状态

`diffwalk mark list [--json] [--reviewed|--unreviewed] [--low-attention] [--stale] [--scope KEY] [--base REF] [--head REF] [--compare MODE]` SHALL 从工作树推导当前范围（与 TUI 相同的 compare 模式、base 自动检测与忽略规则），列出该范围全部变更文件及审阅状态。文本每行 `<reviewed|unreviewed>  <status>  <path>  +A -D`（低关注文件行尾附 `  low`）；`--reviewed` 只列已标记、`--unreviewed` 只列未标记（两者互斥，退出码 2）、`--low-attention` 只列低关注文件；空结果文本 `no files` 退出码 0；命令 MUST 只读打开存储：MUST NOT 创建数据目录或数据库文件、MUST NOT 写入（数据库不存在时视为无标记）。

#### Scenario: 列出全部与过滤
- **WHEN** 当前范围有两个变更文件且只标记了 a.txt，用户运行 `diffwalk mark list` 与 `--reviewed`
- **THEN** 前者列出两行（a.txt reviewed、b.txt unreviewed），后者只列出 a.txt，退出码 0

#### Scenario: 空结果
- **WHEN** 范围没有变更时运行 `diffwalk mark list`
- **THEN** 文本输出 `no files`，退出码 0

### Requirement: diffwalk mark list 的 JSON 输出与指纹校验

`diffwalk mark list --json` MUST 输出 `scope`/`base`/`head`/`compare`/`total`/`reviewed`/`unreviewed`/`files`（每项 `path`/`status`/`added`/`deleted`/`lowAttention`/`reviewed`）；审阅状态 MUST 采用与 TUI 相同的双端 fingerprint 校验，文件内容变化后旧标记不再算已审阅。

#### Scenario: JSON 字段
- **WHEN** 用户运行 `diffwalk mark list --json`
- **THEN** 输出对象含 scope/base/head/compare/total/reviewed/unreviewed 与 files 数组，每项含上述字段

#### Scenario: 标记随文件变化失效
- **WHEN** a.txt 被标记已读后其内容又被修改，用户运行 `diffwalk mark list --reviewed`
- **THEN** a.txt 不再出现在已读列表中（指纹不匹配）

### Requirement: diffwalk mark add/remove 批量修改审阅标记

`diffwalk mark add PATH... [--all] [--dry-run] [--json]` 与 `diffwalk mark remove PATH... [--all] [--dry-run] [--json]` SHALL 只作用当前范围：PATH 按当前工作目录解析（与 git 和 `ignore check` 一致，可为仓库相对路径），解析后必须存在于当前变更文件列表（否则退出码 2 点名该路径且不写库）；`--all` 选中全部变更文件并与位置参数互斥，缺目标与 `--scope` 等用法错误 MUST 在访问仓库/存储前以退出码 2 失败；add MUST 把选中路径按当前双端 fingerprint 写入审阅标记，remove MUST 删除选中路径的标记，其他路径标记 MUST NOT 变化；`--dry-run` MUST NOT 写库也不创建数据库；写入失败（存储不可写/锁失败）MUST 以退出码 1 报错且不打印成功行；成功 MUST 返回退出码 0。

#### Scenario: 添加与移除标记
- **WHEN** 用户运行 `diffwalk mark add a.txt` 后运行 `diffwalk mark list --json`，再运行 `diffwalk mark remove a.txt`
- **THEN** add 后 a.txt 为 reviewed；remove 后 a.txt 回到 unreviewed，另一文件标记不受影响

#### Scenario: 路径校验与 dry-run
- **WHEN** 用户运行 `diffwalk mark add missing.txt`，或 `diffwalk mark add --all a.txt`，或 `diffwalk mark add a.txt --dry-run`
- **THEN** 前两者以退出码 2 失败并说明，数据库不变；dry-run 打印 `would be` 行且数据库不变

### Requirement: diffwalk mark clear 清空范围标记与输出格式

`diffwalk mark clear [--dry-run] [--json]` MUST 清空当前范围的全部已存审阅标记（含失效 fingerprint 与已不在变更列表中的路径；等价清空整范围，而非仅 remove --all）；范围无标记且无写入时 MUST NOT 创建数据库或范围行。add/remove/clear 文本每行 `<path> reviewed|unreviewed`（dry-run 为 `<path> would be reviewed`/`<path> would be unmarked`）；`--json` MUST 输出 `action`（`marked`/`unmarked`）/`scope`/`paths`/`count`（dry-run 附 `dryRun: true`，paths 为选中路径数组）。

#### Scenario: 全部标记与清空
- **WHEN** 用户运行 `diffwalk mark add --all --json` 后运行 `diffwalk mark clear --json`
- **THEN** 前者 action 为 marked、count 等于变更文件数；后者 action 为 unmarked 且 `mark list --reviewed` 输出 `no files`

#### Scenario: dry-run 文本
- **WHEN** 用户运行 `diffwalk mark add a.txt --dry-run`
- **THEN** 输出 `a.txt would be reviewed`，退出码 0

### Requirement: diffwalk mark list 列出失效标记

`diffwalk mark list --stale` MUST 只列出当前范围存储中已失效的标记（fingerprint 不匹配或路径已不在当前变更列表）：文本每行 `<path>  stale`（按路径升序），空结果 `no files`；`--json` 输出 `{scope,base,head,compare,total,stale:true,paths}`，`total` 为路径数；`--stale` 与 `--reviewed`/`--unreviewed`/`--low-attention`/`--scope` 互斥（退出码 2）。

#### Scenario: --stale 列出失效标记
- **WHEN** a.txt 被标记已读后内容被修改（或改回基线使 a.txt 离开变更列表），用户运行 `diffwalk mark list --stale` 与 `--json`
- **THEN** 文本输出 `a.txt  stale`，JSON 中 `stale: true`、`paths` 含 `a.txt`、`total` 等于路径数，退出码 0

### Requirement: diffwalk mark list 列出显式范围标记

`diffwalk mark list --scope KEY` MUST 只读列出该范围已存的标记路径（不做变更文件推导与 fingerprint 校验）：文本每行 `<path>  stored`（按路径升序），空结果 `no files`；`--json` 输出 `{scope,stored:true,total,paths}`；`--scope` 与 `--reviewed`/`--unreviewed`/`--low-attention`/`--base`/`--head`/`--compare` 互斥（退出码 2），数据库不存在时输出空结果（`no files` 或 `paths: []`，退出码 0）且不创建数据库；`mark add/remove/clear` 仍以退出码 2 拒绝 `--scope`。

#### Scenario: --scope 列出存储标记
- **WHEN** 用户先对当前范围运行 `diffwalk mark add --all`，再运行 `diffwalk mark list --scope <该范围 key>`
- **THEN** 文本每行 `<path>  stored`，JSON 中 `stored: true` 且 `paths` 含已存标记路径，退出码 0

#### Scenario: --stale 与 --scope 互斥
- **WHEN** 用户运行 `diffwalk mark list --stale --scope x` 或 `diffwalk mark list --scope x --reviewed`
- **THEN** 以退出码 2 失败并写 stderr

### Requirement: mark list 支持 --sort 与 --reverse 文件排序

`diffwalk mark list` SHALL 接受 `--sort KEY` 与 `--reverse`：KEY 为 `path`（默认）、`size`（added+deleted 降序）、`added`、`deleted`、`status`（状态字母按 A < D < M < R < ? 排序（未跟踪 `?` 最后），平手按路径升序）、`low`（low-attention 在前）、`reviewed`（已审阅在前）或 `unreviewed`（未审阅在前）；`--reverse` 翻转最终顺序。`--sort comments` MUST 以退出码 2 拒绝并说明仅 `comment review` 支持。排序 MUST 作用于文本文件行与 `--json` 的 `files` 数组；默认输出 MUST 逐字节不变；未知 `--sort` 值 MUST 以退出码 2 失败；`--sort`/`--reverse` 与 `--stale` 或 `--scope` 组合 MUST 以退出码 2 拒绝。

#### Scenario: 按大小排序与反向
- **WHEN** 当前范围有 a.txt（+1 -1）、b.txt（+1 -0）、pkg/x_test.go（+1 -0），用户运行 `diffwalk mark list --sort size` 与 `--sort status`
- **THEN** size 排序第一个为 a.txt（2 行改动）随后 b.txt、pkg/x_test.go；status 排序按状态字母升序

#### Scenario: stale 与 scope 拒绝排序
- **WHEN** 用户运行 `diffwalk mark list --stale --sort size` 或 `diffwalk mark list --scope x --reverse`
- **THEN** 退出码 2 并写 stderr

### Requirement: mark add/remove 支持 --stdin 与 --null 读取路径

`diffwalk mark add` 与 `diffwalk mark remove` SHALL 接受 `--stdin`：从标准输入读取路径并与位置参数合并（先位置参数后 stdin，去重保序）。默认换行分隔（每条 TrimSpace，空记录忽略）；`--null` 时 NUL 分隔且路径逐字保留（不裁剪，空记录及 NUL 后的纯换行尾随记录忽略）。`--stdin` 路径优先按当前工作目录解析，若不是当前变更文件则回退按仓库根相对路径解析。`--null` 时文本输出每条记录以 NUL 终止（含 `no files`）；文本写失败 MUST 以退出码 1 报错。

#### Scenario: 换行 stdin
- **WHEN** 用户将 `a.txt\nb.txt\n` 从标准输入传给 `diffwalk mark add --stdin`
- **THEN** a.txt 与 b.txt 都被标记已读，文本逐行 `<path> reviewed`

#### Scenario: NUL stdin 逐字路径
- **WHEN** 路径 `pkg/x_test.go` 以 NUL 分隔从标准输入传给 `diffwalk mark add --stdin --null`
- **THEN** 该路径被标记已读，文本记录以 NUL 结尾

#### Scenario: 混合与去重
- **WHEN** 用户运行 `diffwalk mark add a.txt --stdin` 且标准输入为 `a.txt\nb.txt\n`
- **THEN** 选中路径去重后为 a.txt、b.txt，计数 2

#### Scenario: 子目录中流水线
- **WHEN** 在仓库子目录 `pkg/` 中把 `pkg/x_test.go\x00` 从标准输入传给 `diffwalk mark add --stdin --null`
- **THEN** 该路径按仓库根解析并成功标记，退出码 0

### Requirement: mark --stdin 的校验与错误处理

`--all` 与位置参数或 `--stdin` 互斥（退出码 2）；`--null` 只允许与 `--stdin` 同用且不能与 `--json` 同用（退出码 2）；`--stdin` 读到的路径为空（即使给了位置参数）退出码 2；读取标准输入失败退出码 2；解析后的路径仍必须是当前变更文件（否则退出码 2 点名该路径）。仓库发现与范围推导 MUST 在读取标准输入之前完成，非仓库或无效 ref 立即失败不阻塞。`--dry-run` 与 `--stdin`/`--null` 兼容且不写库。

#### Scenario: 参数错误
- **WHEN** 用户运行 `diffwalk mark add --all --stdin`、`diffwalk mark add --null --stdin --json`、`diffwalk mark add --null a.txt`、`diffwalk mark add a.txt --stdin`（空输入）或 `diffwalk mark add`（无任何目标）
- **THEN** 均以退出码 2 失败并写 stderr，数据库不变

#### Scenario: stdin 中的无效路径
- **WHEN** 标准输入含 `missing.txt`，用户运行 `diffwalk mark add --stdin`
- **THEN** 退出码 2 并点名 missing.txt，数据库不变

#### Scenario: 非仓库快速失败
- **WHEN** 在非 git 目录运行 `diffwalk mark add --stdin`（标准输入未关闭）
- **THEN** 立即以退出码 1 报告不在 git 工作树，不读取标准输入

### Requirement: mark list / --stale / --scope 的 --jsonl 流式输出

`diffwalk mark list --jsonl` SHALL 每行输出一个紧凑 `markFileJSON` 对象（`path/status/added/deleted/lowAttention/reviewed`），顺序与 `--json` 的 `files` 一致（含 `--sort`/`--reverse` 与 `--reviewed`/`--unreviewed`/`--low-attention` 过滤）；无匹配时输出为空（不打印 `no files`）。`mark list --stale --jsonl` MUST 对每个失效路径输出一行 `{"path":..., "stale":true}`，`mark list --scope KEY --jsonl` MUST 对每个存储路径输出一行 `{"path":..., "stored":true}`；无路径时输出为空。`--jsonl` 与 `--json` 互斥（退出码 2；对 `--stale`/`--scope` 同样互斥）。

#### Scenario: 文件逐行输出与排序
- **WHEN** 变更含 a.txt 与 b.txt，运行 `diffwalk mark list --jsonl --sort path`
- **THEN** stdout 每行一个可解析 JSON 对象，首行 path 为 a.txt、次行 b.txt，每行含 reviewed 字段，退出 0

#### Scenario: 无匹配与互斥
- **WHEN** 运行 `diffwalk mark list --jsonl --reviewed`（尚无标记）或 `diffwalk mark list --json --jsonl`
- **THEN** 前者输出为空退出 0，后者 stderr 报互斥退出 2

#### Scenario: stale 与 scope 行
- **WHEN** 运行 `diffwalk mark list --stale --jsonl` 与 `diffwalk mark list --scope KEY --jsonl`
- **THEN** 前者每行 `{"path":..., "stale":true}`，后者每行 `{"path":..., "stored":true}`，无路径时输出为空

### Requirement: diffwalk mark prune 清理失效标记

`diffwalk mark prune [--dry-run] [--json] [--base REF] [--head REF] [--compare MODE]` SHALL 从工作树推导当前范围，删除该范围中失效的审阅标记（fingerprint 不再校验通过或路径已离开变更列表），MUST 保留仍有效的标记；非 `--dry-run` 且存在失效标记时 MUST 在一次存储事务中删除这些标记；`--dry-run` 与无失效标记时 MUST NOT 创建数据库或作用域行；`--scope`、未知标志、多余参数 MUST 以退出码 2 失败；读取已存标记失败时 MUST 以退出码 1 失败且 MUST NOT 删除任何标记。文本每行 `<path>  pruned`（dry-run 为 `<path>  would be pruned`），无失效标记输出 `no files`；`--json` MUST 输出 `{action:"pruned", scope, paths, count}`（dry-run 附 `dryRun:true`，paths 为数组）。

#### Scenario: 只清失效标记
- **WHEN** 范围内 a.txt 标记仍有效、b.txt 内容已变化，运行 `diffwalk mark prune --json`
- **THEN** b.txt 的标记被删除，a.txt 仍为 reviewed，输出 action 为 pruned 且 count 为 1

#### Scenario: dry-run 与无失效标记
- **WHEN** 运行 `diffwalk mark prune --dry-run`，或范围没有失效标记
- **THEN** 不写入存储且输出 would be pruned 或无失效标记的 no files

#### Scenario: 拒绝 --scope 与多余参数
- **WHEN** 运行 `diffwalk mark prune --scope x` 或附带位置参数
- **THEN** 以退出码 2 失败且不修改任何标记

### Requirement: mark list --sort 新增 low/reviewed/unreviewed

`diffwalk mark list --sort KEY` SHALL 额外接受 `low`（low-attention 文件在前）、`reviewed`（已审阅文件在前）与 `unreviewed`（未审阅文件在前）；平手一律按路径升序，`--reverse` 翻转最终顺序（含平手），并 MUST 同时作用于文本、`--json` 的 `files` 数组与 `--jsonl` 行顺序；`--sort comments` MUST 以退出码 2 拒绝并说明仅 `comment review` 支持；未知 `--sort` 值 MUST 以退出码 2 失败并列出 path, size, added, deleted, status, low, reviewed, unreviewed；默认（不带 `--sort`/`--reverse`）输出 MUST 逐字节不变。

#### Scenario: 按审阅状态与低关注排序
- **WHEN** 当前范围有已审阅文件、未审阅普通文件与 low-attention 文件，用户运行 `diffwalk mark list --sort reviewed`、`--sort unreviewed` 与 `--sort low`
- **THEN** 分别把已审阅、未审阅、low-attention 文件排在前，并列按路径；`--reverse` 后顺序完全反转

#### Scenario: comments 键在 mark list 被拒绝
- **WHEN** 用户运行 `diffwalk mark list --sort comments`
- **THEN** 以退出码 2 失败，stderr 说明 comments 仅由 comment review 支持

### Requirement: mark add/remove --stdin 接受 JSONL 路径行

`diffwalk mark add --stdin` 与 `diffwalk mark remove --stdin` 在非 `--null` 模式下 SHALL 逐行读取标准输入：空行跳过；以 `{` 开头的行按严格 JSON 对象解析，只取字符串字段 `path`（可含 `mark list --jsonl` 的其它已知字段 `status`/`added`/`deleted`/`lowAttention`/`reviewed`/`stale`/`stored`，以任意 JSON 类型出现并忽略之，以便直接管道 `mark list` 各 `--jsonl` 形态），未知字段、重复键或大小写变体、尾随内容、非对象或空 `path` MUST 以退出码 2 失败并点名行号；其余行按纯文本路径处理（既有行为不变）。JSONL 行与纯文本行可混合出现；重复路径去重、`--dry-run` 与 `--json` 语义不变。

#### Scenario: JSONL 行批量标记
- **WHEN** 输入两行 `{"path":"a.txt"}` 与 `{"path":"b.txt"}`，用户运行 `diffwalk mark add --stdin`
- **THEN** a.txt 与 b.txt 均被标记已审阅，退出码 0

#### Scenario: 直接管道 mark list --jsonl
- **WHEN** 用户运行 `diffwalk mark list --jsonl | diffwalk mark add --stdin`
- **THEN** 范围内全部变更文件被标记已审阅（`markFileJSON` 的其它字段被忽略）

#### Scenario: JSONL 错误行与未知字段
- **WHEN** 输入含 `{"id":"a.txt"}`、`{"path":""}`、重复键或行尾多余内容的 JSONL 行
- **THEN** 以退出码 2 失败并在 stderr 点名行号，任何标记均未写入

#### Scenario: 混合与纯文本兼容
- **WHEN** 输入 `a.txt` 与 `{"path":"b.txt"}` 两行，或使用 `--null` 的 NUL 分隔路径
- **THEN** 两种格式各自按既有语义处理，路径均被标记/取消标记

### Requirement: mark list --limit/--offset 分页

`diffwalk mark list` SHALL 接受 `--limit N`（正整数）与 `--offset N`（非负整数），在 `--reviewed`/`--unreviewed`/`--low-attention` 过滤与 `--sort`/`--reverse` 排序之后对文件行分页：`--offset` 跳过前 N 行、`--limit` 最多保留 N 行。分页 MUST 同时作用于文本文件行、`--json` 的 `files` 数组与 `--jsonl` 行；`total`/`reviewed`/`unreviewed` 计数 MUST 保持过滤后的全量值；`--json` 在显式给出时附加 `limit`/`offset` 字段；越界页返回空 `files`（`[]`）、`--jsonl` 无输出、文本 `no files`，退出码 0。非法值退出 2；`--limit`/`--offset` 与 `--stale` 或 `--scope` 组合 MUST 以退出码 2 拒绝。

#### Scenario: 分页与排序
- **WHEN** 当前范围有 3 个变更文件，用户运行 `diffwalk mark list --sort size --limit 2 --offset 1`
- **THEN** 文本与 `--json` 的 `files` 返回按 size 排序后的第 2、3 个文件，`total` 仍为 3

#### Scenario: 越界页
- **WHEN** 用户运行 `diffwalk mark list --offset 99 --json` 与 `--jsonl`
- **THEN** JSON 的 `files` 为 `[]`、`--jsonl` 无输出、文本 `no files`，退出码 0

#### Scenario: 非法值与冲突
- **WHEN** 用户运行 `diffwalk mark list --limit 0`、`--offset -1` 或 `--stale --limit 1` 或 `--scope x --offset 1`
- **THEN** 均以退出码 2 失败并在 stderr 说明

### Requirement: 文件树排序键与 CLI 分诊语义一致

`diff.SortOrder` SHALL 提供 `low`、`reviewed`、`unreviewed` 三种排序键，语义 MUST 与 `mark list --sort` 的同名键一致：匹配文件置前，其余按 path/name 升序，并列按 name；目录同级仍按 name 排序。

#### Scenario: diff 包排序结果

- **WHEN** 用 `SortTreeRecursive` 对含低关注、已审阅、未审阅文件的树分别按 `SortLow`、`SortReviewed`、`SortUnreviewed` 排序
- **THEN** 匹配文件分别排在同级文件前列，同类文件按 name 升序，目录仍排在文件前

### Requirement: mark list 支持忽略空白视图

`diffwalk mark list`（普通列表模式）SHALL 支持 `--ignore-whitespace` 与 `--no-ignore-whitespace`（互斥，同时给出退出码 2），未显式给标志时按 `DIFFWALK_WHITESPACE` 默认；开启时 MUST 用 `git diff -w` 语义隐藏仅空白改动的文件，文本/`--json`/`--jsonl`、过滤、排序与分页都基于过滤后的文件，`--json` 仅生效时带 `ignoreWhitespace: true`。

#### Scenario: mark list 隐藏仅空白文件
- **WHEN** 当前范围含仅空白改动文件 a.txt（已标记已读）与实质改动文件 b.txt，用户运行 `diffwalk mark list --ignore-whitespace --json`
- **THEN** 文件数组只含 b.txt，`total` 为 1，JSON 含 `ignoreWhitespace: true`

#### Scenario: 环境变量默认与覆盖
- **WHEN** `DIFFWALK_WHITESPACE=true`，用户运行 `diffwalk mark list --no-ignore-whitespace`
- **THEN** 列表包含完整变更集（含 a.txt），JSON 不带 `ignoreWhitespace`

#### Scenario: 与 stale/scope 冲突
- **WHEN** 用户运行 `diffwalk mark list --stale --ignore-whitespace` 或 `diffwalk mark list --scope KEY --no-ignore-whitespace`
- **THEN** 以退出码 2 失败并提示不能组合

#### Scenario: 写命令不受影响
- **WHEN** `DIFFWALK_WHITESPACE=1`，用户运行 `diffwalk mark add --all` 或 `diffwalk mark clear`
- **THEN** 作用于完整变更集；`--ignore-whitespace` 作为未知标志以退出码 2 失败

### Requirement: diff 页 v/V 切换审阅标记

diff 页 SHALL 支持 `v` 切换当前文件的审阅标记、`V` 切换整个变更集的所有标记（与树页 `V` 相同逻辑）：`v` MUST 立即更新树节点、目录计数、审阅过滤/排序与持久化存储（只重算该文件指纹），并在状态栏提示 `marked reviewed` 或 `unreviewed`；`V` 在存在未审阅文件时全部标为已审阅并提示 `marked N files reviewed`，否则清空全部标记并提示 `cleared N reviewed mark(s)`。无当前文件（`diffPath` 为空或不在变更集）时 `v`/`V` MUST 为 no-op。

#### Scenario: diff 页 v 取消已读
- **WHEN** 用户打开 a.txt 的 diff（已自动标为 reviewed）后按 `v`
- **THEN** a.txt 变为 unreviewed、状态栏提示 `unreviewed`，重新打开该文件前 reload 不再视为已审阅，存储中的标记被删除

#### Scenario: diff 页 v 重新标记
- **WHEN** 文件为 unreviewed 时在 diff 页按 `v`
- **THEN** 文件变为 reviewed 并写库，树页目录计数同步

#### Scenario: diff 页 V 全部切换
- **WHEN** 变更集含 2 个文件且仅 1 个已审阅时在 diff 页按 `V`
- **THEN** 两个文件均变为 reviewed，状态栏提示 `marked 1 file reviewed`；再按 `V` 清空并提示 `cleared 2 reviewed marks`

### Requirement: mark list --count 与 lowAttention 计数
`diffwalk mark list --count` SHALL 只输出计数：文本为 `<N> files`，`--json` 为
`{total,reviewed,unreviewed,lowAttention}`（均为应用 `--reviewed`/`--unreviewed`/
`--low-attention` 过滤后、分页前的计数）；`--count` 与 `--jsonl`、`--stale`、`--scope`
互斥（exit 2）。常规 `mark list --json` SHALL 额外输出 `lowAttention`（全量变更文件中
的低关注文件数）。

#### Scenario: 过滤后计数
- **WHEN** 变更集有 3 个文件（1 个已审、1 个低关注），运行 `diffwalk mark list --count --json --unreviewed`
- **THEN** 输出 `{"total":2,"reviewed":0,"unreviewed":2,"lowAttention":...}`（按未审过滤后的文件数）

#### Scenario: count 与 jsonl 互斥
- **WHEN** 运行 `diffwalk mark list --count --jsonl`
- **THEN** 退出码 2

### Requirement: mark add/remove --path glob 批量选择
`diffwalk mark add --path PATTERN` 与 `diffwalk mark remove --path PATTERN` SHALL 选择当前比较
变更文件中匹配该 glob（`*`/`?`/`[...]` 单节，`**` 跨任意多节）的文件作为目标；`--path` 可重复
并与位置参数、`--all` 互斥（exit 2），可与 `--stdin`/`--dry-run`/`--json` 组合（stdin 路径与
pattern 匹配取并集）。无匹配时 MUST 退出 0，文本输出 `no files match <pattern>`，`--json` 输出
空 `paths`/`count: 0`。

#### Scenario: 匹配并标记
- **WHEN** 变更文件为 a.txt、b.txt、pkg/x_test.go，运行 `diffwalk mark add --path 'pkg/**' --json`
- **THEN** 仅 pkg/x_test.go 被标记，输出 `count: 1`

#### Scenario: 互斥
- **WHEN** 运行 `diffwalk mark add --all --path '*.txt'`
- **THEN** 退出码 2

### Requirement: mark list --path 路径过滤
`diffwalk mark list --path PATTERN`（可重复，glob 语义与 `mark add --path` 相同：
`*`/`?`/`[...]` 单段、`**` 跨段、区分大小写、逗号不拆、多 pattern 并集）SHALL 只列出
匹配的变更文件；`--reviewed`/`--unreviewed`/`--low-attention` 与之取交集，`--sort`/
`--reverse`/`--limit`/`--offset`、`--json`/`--jsonl`、`--count [--json]` 与空白视图均
基于过滤后的文件集，计数为过滤后、分页前；与 `--stale`/`--scope` 互斥（exit 2）；
非法 glob 或缺失值 exit 2；无匹配时输出 `no files`（exit 0）。

#### Scenario: 按路径过滤并计数
- **WHEN** 变更集含 `a.txt`、`sub/b.txt`、`pkg/x_test.go`，运行 `diffwalk mark list --path 'sub/**' --count --json`
- **THEN** 计数只含 `sub/b.txt`（total 为 1）

#### Scenario: 互斥与非法 glob
- **WHEN** 运行 `diffwalk mark list --path 'sub/**' --stale` 或 `diffwalk mark list --path '['`
- **THEN** 均退出 2 并输出错误说明

### Requirement: diff 页书签持久化到范围存储
diff 页的 `B` 书签 SHALL 持久化到全局 SQLite 的 `bookmarks` 表，按仓库与当前范围 scope 隔离（`repo_key`、`scope_key`、`path`、`anchor_key` 主键），切换书签时写入或删除对应行；加载/刷新范围时 MUST 读取当前 scope 的全部书签恢复书签集合与 `'` 跳转；`DeleteScopes`（`comment scopes --prune`）MUST 一并删除该 scope 的书签。存储不可用时 TUI 书签 MUST 仍以内存方式工作且不报错；读路径（`OpenReadOnly`）MUST NOT 创建表或写数据库。

#### Scenario: 重新加载恢复书签
- **WHEN** 用户在 diff 页对 `a.txt` 第 2 行按 `B` 加书签，随后重载或重建模型并再次打开该文件
- **THEN** 该行仍显示书签标记，`'` 能跳转到该书签

#### Scenario: 取消书签删除持久行
- **WHEN** 用户对已加书签的行再次按 `B`
- **THEN** 存储中对应的 `bookmarks` 行被删除，重载后书签不再出现

#### Scenario: scope 隔离与清理
- **WHEN** 用户在范围 A 加书签后切换到范围 B，或运行 `comment scopes --prune` 删除范围 A
- **THEN** 范围 B 看不到范围 A 的书签；范围 A 被删除后其书签行一并清除

### Requirement: diffwalk bookmark list 列出书签
`diffwalk bookmark list [--json|--jsonl] [--scope KEY] [--path PATTERN]... [--sort path|line] [--reverse] [--base REF] [--head REF] [--compare MODE]` SHALL 列出派生范围（或显式 `--scope`）的 diff 页书签。默认按 `path`（path/line/anchor）排序，`--sort line` 按 line/path/anchor，`--reverse` 反转；`--path` 为可重复 gitignore 风格 glob 并集。文本行 `<path>:<line>  new N|old M`，无书签输出 `no bookmarks`；`--json` 输出 `scope/base/head/compare/bookmarks`，`--jsonl` 每行一个 `{path,old,new,line,anchorKey}`；`list` MUST 只读且不创建数据库。

#### Scenario: list 文本与 JSON
- **WHEN** 当前范围在 `a.txt` new 2 与 `b.txt` old 3 有书签，运行 `diffwalk bookmark list` 与 `--json`
- **THEN** 文本按 path 输出两行 `<path>:<line>  new 2` / `old 3`，JSON 的 `bookmarks` 含两项且 `scope/base/head/compare` 齐全

#### Scenario: 显式 scope
- **WHEN** 运行 `diffwalk bookmark list --scope KEY --json`
- **THEN** 只读输出该 scope 书签，JSON 带 `stored:true` 且无 base/head/compare

### Requirement: diffwalk bookmark 增删与清空
`diffwalk bookmark add|remove` SHALL 以 `PATH:LINE` 或 `--path PATH (--new N | --old M)` 增删当前派生范围的一个书签，幂等（已存在/不存在时 `changed=false`），文本输出 `bookmarked`/`unbookmarked <path>:<line>`（已处于目标状态时输出 `already bookmarked|unbookmarked`），`--json` 输出 `{action,scope,path,old,new,anchorKey,changed}`；目标必须位于派生变更集且是该文件对应侧 diff 的 anchor（否则退出 1）。`clear [--dry-run] [--json]` 清空范围全部书签并输出 `{action,scope,paths,count}`。`--dry-run` MUST 只预览不写；只读与 dry-run MUST NOT 创建数据库。

#### Scenario: add/remove 幂等与 dry-run
- **WHEN** 运行 `diffwalk bookmark add a.txt:2 --json` 两次，再运行 `remove a.txt:2 --dry-run`
- **THEN** 第一次 `changed=true`，第二次 `changed=false`（文本 `already bookmarked`）；dry-run 输出 `changed=true` 但书签仍在

#### Scenario: anchor 校验
- **WHEN** 运行 `diffwalk bookmark add other.txt:1` 或 `diffwalk bookmark add --path a.txt --old 99`
- **THEN** 退出 1 并说明路径不在变更集或行不在该文件 diff 中，不写入书签

#### Scenario: clear 输出
- **WHEN** 范围有两个书签时运行 `diffwalk bookmark clear --json`
- **THEN** 输出 `{action:"cleared",scope,count:2}`，随后 `list` 输出 `no bookmarks`

### Requirement: diffwalk bookmark 参数与退出码
`bookmark` 的 `--scope` 仅 `list` 接受，`add`/`remove`/`clear` MUST 拒绝并退出 2；`list --scope` 与 `--base`/`--head`/`--compare` 互斥（退出 2）；用法错误退出 2，仓库或范围错误退出 1；`help`/`-h`/`--help` MUST 打印 usage 并以 0 结束；未知子命令退出 2。

#### Scenario: 写命令拒绝 --scope
- **WHEN** 运行 `diffwalk bookmark add --scope KEY a.txt:2` 或 `diffwalk bookmark clear --scope KEY`
- **THEN** 退出 2 并说明仅 list 支持 `--scope`

#### Scenario: help 与错误
- **WHEN** 运行 `diffwalk bookmark help` 或 `diffwalk bookmark bogus`
- **THEN** 前者 stdout 含 `usage:` 且退出 0，后者退出 2

### Requirement: diffwalk bookmark checks 诊断书签状态
`diffwalk bookmark checks` SHALL 按派生 scope（或显式 `--scope KEY`）逐条列出书签并判定 `status`：`ok`（路径在变更集且锚点在对应侧 diff）、`stale-file`（路径不在变更集）、`stale-line`（锚点不在对应侧 diff）；文本行 `<status>  <path>:<line>  new N|old M`，无书签输出 `no bookmarks`；`--json` 输出 `{scope,base,head,compare,stale,bookmarks}`（`stale` 统计非 `ok` 条目，含 git 失败记 `status:"error"` 的条目，此时退出 1），`--jsonl` 每行一个 `{path,old,new,line,anchorKey,status,reason}`；支持 `--path PATTERN`、`--sort path|line`、`--reverse`；`--scope` 与 `--base/`--head/`--compare` 互斥（exit 2）；checks MUST 只读且不创建数据库，stale 条目属正常结果退出 0。

#### Scenario: 区分 ok 与 stale
- **WHEN** 范围中有 `a.txt` new 2（有效）、`ghost.txt` new 1（不在变更集）与 `a.txt` --old 99（不在 diff）的书签，运行 `diffwalk bookmark checks --json`
- **THEN** 输出三项 status 依次为 `ok`、`stale-file`、`stale-line`，`stale: 2`，退出 0

#### Scenario: 显式 scope 与只读
- **WHEN** 在无数据库的新 DIFFWALK_HOME 下运行 `diffwalk bookmark checks --scope KEY --json`
- **THEN** 输出 `stored:true` 且不创建数据库

### Requirement: diffwalk bookmark prune 清理 stale 书签
`diffwalk bookmark prune [--dry-run] [--json]` SHALL 删除当前派生 scope 中 status 非 `ok` 的书签（判定同 checks）；文本每行 `<path>:<line>  new N|old M  pruned`（dry-run 为 `would be pruned`），无 stale 输出 `no stale bookmarks`；`--json` 输出 `{action:"pruned",scope,paths,count,dryRun?}`；`--scope` MUST 被拒绝（exit 2）；`--dry-run` 与无 stale 时 MUST NOT 创建数据库；只删除 stale 行，有效书签与其他 scope 不变。

#### Scenario: prune dry-run 与真实删除
- **WHEN** 范围有有效书签与 stale 书签各一，先运行 `diffwalk bookmark prune --dry-run`，再运行 `diffwalk bookmark prune --json`
- **THEN** dry-run 输出 `would be pruned` 且书签仍在；真实 prune 后 `count:1`，`list` 只剩有效书签

### Requirement: diffwalk bookmark add/remove --stdin 批量输入
`diffwalk bookmark add|remove --stdin` SHALL 从标准输入读取 JSONL（每行含 `path`，可带 `:LINE` 后缀，以及 `new`/`old` 或 `anchorKey`），全部行先解析校验后才执行；非法 JSON/未知字段/非正行号/缺字段整体退出 2 且不写；逐条执行时锚点无效的行记入 `results[].error`（不写该行，其余继续），有 failed 时退出 1，否则 0；`--json` 输出 `{action,scope,results,changed,unchanged,failed,dryRun?}`；`--stdin` 与位置 `PATH:LINE` 或 `--path/`--new/`--old` 互斥（exit 2）；`--dry-run` 只读且不创建数据库。

#### Scenario: 批量混合有效与坏锚点
- **WHEN** 对 `{"path":"a.txt","new":2}\n{"path":"ghost.txt","new":1}` 运行 `diffwalk bookmark add --stdin --json`
- **THEN** 有效行写入且 `changed:1`，坏锚点行 `error` 非空且 `failed:1`，退出 1

#### Scenario: 坏输入整体拒绝
- **WHEN** 运行 `diffwalk bookmark add --stdin` 并输入 `{"path":"a.txt","new":0}` 或非法 JSON
- **THEN** 退出 2 且不写入任何书签

### Requirement: diffwalk bookmark list --side 过滤
`diffwalk bookmark list --side new|old` SHALL 只保留对应锚点侧的书签（`new` 保留 `old==0`，`old` 保留 `new==0`），发生在 `--path` 过滤之后、排序之前；与 `--json/`--jsonl/`--sort/`--reverse` 组合；未知值 exit 2。

#### Scenario: 按侧过滤
- **WHEN** 范围有 `a.txt` new 2 与 `b.txt` old 1 两个书签，运行 `diffwalk bookmark list --side old`
- **THEN** 只输出 `b.txt:1  old 1` 一行
