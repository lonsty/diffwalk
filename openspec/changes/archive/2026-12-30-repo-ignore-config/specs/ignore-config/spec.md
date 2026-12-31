# Spec Delta

## ADDED Requirements

### Requirement: 仓库级 .diffwalkignore 分层规则

系统 SHALL 在仓库根目录存在可读的 `.diffwalkignore` 时，把其中的规则追加在基础规则（全局配置文件存在时为全局规则，否则内置默认）之后，按"后匹配覆盖先匹配"生效，因此本地规则可用 `!pattern` 取消全局或默认规则；本地文件不存在时 MUST 不追加任何规则且不报错。本地文件存在但不可读或为目录时 MUST 报告错误并继续使用基础规则。规则来源 MUST 以 `default`/`file`/`repo` 区分。TUI、`mark`、`comment review`、`stats`、`--debug-diff`、`doctor` 与 `ignore` 子命令 MUST 使用同一分层结果；`ignore init` 仍只写全局配置文件。

#### Scenario: 仓库规则追加并覆盖默认
- **WHEN** 仓库根目录存在 `.diffwalkignore` 内容为 `!go.sum` 与 `*.md`，运行 `diffwalk ignore check go.sum README.md`
- **THEN** `go.sum` 为 not low-attention（来源 repo），`README.md` 为 low-attention（来源 repo）

#### Scenario: 本地文件不可读
- **WHEN** `.diffwalkignore` 是目录或权限不可读，运行 `diffwalk ignore check go.sum`
- **THEN** 以退出码 2 失败并说明错误，内置默认规则仍生效

#### Scenario: 变更列表生效
- **WHEN** 仓库 `.diffwalkignore` 含 `*.md`，变更集含 `notes.md`
- **THEN** `diffwalk mark list` 与 `diffwalk stats` 把 `notes.md` 视为 low-attention

### Requirement: ignore rules/path 报告仓库本地配置

`diffwalk ignore rules [--json]` 与 `diffwalk ignore path [--json]` 在仓库内 MUST 额外报告仓库本地配置文件：JSON 增加 `repoPath`（有仓库时）、`repoExists`，`rules` 的 `rules` 数组包含本地规则（每项 `source` 为 `repo`）且增加 `repoRules`（有本地文件时或以空数组）；文本模式追加 `repo: <path>` 与 `repo exists: yes|no` 行。非仓库目录下运行 MUST 保持原输出（不出现 repo 字段）；`ignore check` 的 `source` 字段 MUST 为决定规则的来源（`default`/`file`/`repo`）。

#### Scenario: rules 列出本地规则
- **WHEN** 仓库 `.diffwalkignore` 含 `*.md`，运行 `diffwalk ignore rules --json`
- **THEN** 输出含 `repoPath`、`repoExists:true`、`repoRules`（含 pattern `*.md`、source `repo`），`rules` 中也含该规则

#### Scenario: check 来源为 repo
- **WHEN** 仓库 `.diffwalkignore` 含 `*.md`，运行 `diffwalk ignore check --json notes.md`
- **THEN** 项 `lowAttention` 为 true、`source` 为 `repo`
