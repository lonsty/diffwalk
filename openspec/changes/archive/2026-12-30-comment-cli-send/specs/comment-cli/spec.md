# Spec Delta

## ADDED Requirements

### Requirement: comment sessions 子命令列出运行中的 Claude Code 会话

`diffwalk comment sessions [--json] [--match QUERY]` SHALL 复用 Claude Code 会话登记发现逻辑（`$CLAUDE_CONFIG_DIR/sessions`，默认 `~/.claude/sessions`）列出本机运行中的会话，跳过备用池、已退出进程、缺失套接字的记录；文本模式每行 MUST 包含显示名、会话 ID、状态与（经 `~` 缩写）工作目录，不可发送的会话 MUST 标注 `(not sendable)`，无会话时输出 `no running Claude sessions`；`--json` MUST 输出字段 `pid`/`sessionId`/`name`/`cwd`/`status`/`sendable` 的数组（空为 `[]`）；`--match QUERY` SHALL 按现有 `MatchQuery` 规则（名称、目录含 `~` 形式、会话 ID 大小写不敏感子串）过滤；`--match=` 空值与未知标志 MUST 以退出码 2 失败；命令 MUST NOT 启动任何进程或修改数据库。

#### Scenario: 列出会话与过滤
- **WHEN** 登记目录有可发送会话 `alpha` 与不可发送会话 `beta`，用户运行 `diffwalk comment sessions` 后运行 `--match alpha`
- **THEN** 前者列出两行且 `beta` 带 `(not sendable)`，后者只列出 `alpha`，退出码 0

#### Scenario: 无会话与 JSON
- **WHEN** 登记目录为空或不存在，用户运行 `diffwalk comment sessions --json`
- **THEN** 标准输出 `[]`，退出码 0；文本模式输出 `no running Claude sessions`

#### Scenario: 参数错误
- **WHEN** 用户运行 `diffwalk comment sessions --match=` 或带多余位置参数
- **THEN** 以退出码 2 失败并说明

### Requirement: comment send 目标解析与错误处理

`diffwalk comment send --to TARGET [--dry-run] [--json] [--status ...] [--path ...] [--author ...] [--text ...] [--scope KEY] [--base REF] [--head REF] [--compare MODE]` SHALL 按与 `export` 相同的范围推导、过滤与 open 评论集合生成 Markdown 文本，并把 `--to` 解析为当前运行会话：先精确匹配会话 ID，再匹配显示名（大小写不敏感）、会话 ID 前缀或 PID 字符串；`--status` 只接受 `open`（其他值退出码 2）。无匹配 MUST 以退出码 1 失败并列出现有会话；多个匹配 MUST 以退出码 1 失败并点名候选；缺少 `--to`、空值、多余位置参数 MUST 以退出码 2 失败；当前集合没有 open 评论时 MUST 以退出码 1 失败并提示 `no open comments`，且不写副本不发送。

#### Scenario: 目标解析错误
- **WHEN** 用户运行 `diffwalk comment send --to missing` 或 `--to` 同时匹配两个会话
- **THEN** 以退出码 1 失败并在标准错误分别说明无匹配（列出现有会话）或点名多个候选

#### Scenario: 无评论与参数错误
- **WHEN** 当前范围没有 open 评论，或用户省略 `--to`
- **THEN** 前者退出码 1 并提示 `no open comments`（不写副本不连接），后者退出码 2

### Requirement: comment send 投递与输出

真实发送时 `diffwalk comment send` MUST 先原子写 `.git/diffwalk/comments.md` 副本（发送失败仍保留），再经会话本地 Unix 套接字发送 auth 与 user 两帧（复用 `internal/claude` 协议与超时）；会话不可发送或已退出 MUST 以退出码 1 失败并输出原因；显式 `--scope` 使 outdated 状态未知且未传 `--status` 时 MUST 在标准错误警告并跳过 outdated 过滤（与 `export` 一致）。`--dry-run` MUST NOT 写副本或连接套接字。`--json` MUST 输出 `action`（`sent`）/`session`/`sessionId`/`pid`/`copy`/`count`（`--dry-run` 时 `copy` 为空串并附加 `dryRun: true`）；命令 MUST NOT 启动新 Claude 进程或修改评论、范围、标记记录。

#### Scenario: 成功发送并写副本
- **WHEN** 当前范围有 open 评论且运行中会话 `alpha` 的套接字可用，用户运行 `diffwalk comment send --to alpha`
- **THEN** 套接字先收到 auth 帧再收到含导出 Markdown 的 user 帧，`.git/diffwalk/comments.md` 含相同文本，标准输出提示已发送数量与会话，退出码 0

#### Scenario: dry-run 不发送
- **WHEN** 用户运行 `diffwalk comment send --to alpha --dry-run --json`
- **THEN** 输出 `action` 为 `sent`、`dryRun` 为 true、`copy` 为空串且 `count` 为 open 评论数，套接字未收到连接，仓库未生成副本

#### Scenario: 会话不可发送或已退出
- **WHEN** 目标会话缺少令牌或已退出后用户运行 `diffwalk comment send --to <name>`
- **THEN** 以退出码 1 失败并输出可读原因，副本仍保留在 `.git/diffwalk/comments.md`
