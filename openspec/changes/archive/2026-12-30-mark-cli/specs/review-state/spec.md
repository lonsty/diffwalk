# Spec Delta

## ADDED Requirements

### Requirement: diffwalk mark list 列出范围变更的审阅状态

`diffwalk mark list [--json] [--reviewed|--unreviewed] [--low-attention] [--base REF] [--head REF] [--compare MODE]` SHALL 从工作树推导当前范围（与 TUI 相同的 compare 模式、base 自动检测与忽略规则），列出该范围全部变更文件及审阅状态。文本每行 `<reviewed|unreviewed>  <status>  <path>  +A -D`（低关注文件行尾附 `  low`）；`--reviewed` 只列已标记、`--unreviewed` 只列未标记（两者互斥，退出码 2）、`--low-attention` 只列低关注文件；空结果文本 `no files` 退出码 0；`--scope` MUST 以退出码 2 拒绝；命令 MUST 只读打开存储：MUST NOT 创建数据目录或数据库文件、MUST NOT 写入（数据库不存在时视为无标记）。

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
