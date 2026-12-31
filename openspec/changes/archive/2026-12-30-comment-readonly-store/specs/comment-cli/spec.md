# Spec Delta

## ADDED Requirements

### Requirement: comment 只读子命令不创建数据库

`diffwalk comment` 的只读子命令（`list`、`export`、`summary`、`show`、`scopes` 的非 `--prune` 模式）与全部 `--dry-run` 预览（`resolve`/`reopen`/`delete` 含 `--all`、`scopes --prune`、`send`）MUST 以只读方式打开存储：数据库文件不存在时按空数据处理（空列表、空计数、`no comments`/`no stored scopes` 等既有空输出，退出码按既有规则 0；`show` 查不到 id 仍退出 1），MUST NOT 创建 `DIFFWALK_HOME` 目录或 `diffwalk.db`，MUST NOT 写入任何行。写命令（`add`/`reply`/`edit`/`resolve`/`reopen`/`delete` 非 dry-run、`scopes --prune` 非 dry-run）仍以可写方式打开并按需创建数据库。

#### Scenario: 全新环境只读查询不建库
- **WHEN** DIFFWALK_HOME 指向空目录，用户依次运行 `diffwalk comment list`、`comment summary`、`comment export`、`comment scopes`、`comment scopes --json`
- **THEN** 均退出 0 并输出空结果（`no comments`/`0` 计数/`no stored scopes`/`[]`），DIFFWALK_HOME 仍为空且不存在 `diffwalk.db`

#### Scenario: 全部 dry-run 预览不建库
- **WHEN** DIFFWALK_HOME 指向空目录，用户运行 `diffwalk comment resolve --all --dry-run --as Claude`、`reopen --all --dry-run`、`delete --all --dry-run`、`scopes --prune --as Claude --dry-run`、`send --to x --dry-run`
- **THEN** 均不创建 `DIFFWALK_HOME` 或 `diffwalk.db`，输出既有空结果文案

#### Scenario: 损坏的存储报错
- **WHEN** `diffwalk.db` 是损坏文件，用户运行 `diffwalk comment list`/`summary`/`export`/`scopes`
- **THEN** 均以退出码 1 报错并写 stderr，而非输出空数据

#### Scenario: show 与 dry-run 预览
- **WHEN** DIFFWALK_HOME 指向空目录，用户运行 `diffwalk comment show <id>` 或 `diffwalk comment delete <id> --as Claude --dry-run`
- **THEN** 不创建数据库（show 退出 1 并报告 id 不存在；dry-run 退出 1 报告 not found）

#### Scenario: 已有数据库时只读行为不变
- **WHEN** 数据库存在且含评论，用户运行 `diffwalk comment list --json` 与 `comment summary`
- **THEN** 输出与改动前一致（评论、计数与范围信息完整），数据库内容不被修改

#### Scenario: 写命令仍可创建数据库
- **WHEN** DIFFWALK_HOME 指向空目录，用户运行 `diffwalk comment add --path ... --as Claude --message hi`（或 reply/resolve/delete 非 dry-run）
- **THEN** 正常创建数据库并写入（与改动前一致）

### Requirement: comment 只读打开不产生 WAL 伴随文件且损坏时报错

只读打开的数据库若已 checkpoint（同目录无 `-wal` 文件）时 MUST NOT 创建 `-wal`/`-shm` 伴随文件；数据库文件存在但损坏或不可读时，只读子命令（`list`/`export`/`summary`/`show`/`scopes`）MUST 以退出码 1 报错并写 stderr，而非静默输出空数据。

#### Scenario: 无 WAL 伴随文件
- **WHEN** 数据库已 checkpoint（无 `-wal`/`-shm`），用户运行 `diffwalk comment list --json`、`summary`、`scopes --json`、`export`
- **THEN** 均成功且 `-wal`/`-shm` 文件不存在

#### Scenario: 损坏的存储报错
- **WHEN** `diffwalk.db` 是损坏文件，用户运行 `diffwalk comment list`/`summary`/`export`/`scopes`
- **THEN** 均以退出码 1 报错并写 stderr，而非输出空数据
