# Spec Delta

## ADDED Requirements

### Requirement: --debug-diff 支持 --json 结构化输出
`diffwalk --debug-diff --json` SHALL 在 stdout 输出单个两空格缩进的 JSON 对象而非文本行；字段定义见「--debug-diff JSON 字段契约」。不带 `--json` 时文本输出 MUST 逐字节保持不变；`--json` MUST 可与位置参数 base/head 及 `--compare` 共存；参数/compare 错误仍写 stderr 并以 1 退出。命令行 usage 与 README MUST 提及 `--json`。

#### Scenario: 仓库内 JSON 输出字段完整
- **WHEN** 在含一个修改文件、一个重命名文件和一个低关注文件的仓库运行 `diffwalk --debug-diff --json`
- **THEN** 输出可解析为 JSON，`files` 包含对应条目（重命名带 `oldPath`，锁文件 `lowAttention=true`），`scope.kind` 为 `mr`，`comments.files` 为 `[]`，退出码 0

#### Scenario: 仓库外 JSON 输出
- **WHEN** 在非 git 目录运行 `diffwalk --debug-diff --json`
- **THEN** `repoRoot` 为 `null`，`repos` 列出扫描到的仓库 `rel` 与 `branch`，退出码 0

### Requirement: --debug-diff JSON 字段契约
JSON 对象 MUST 包含这些键：`repoRoot`（仓库外 `null`）、`compare`、`mergeBase`、`base`/`head`（`{label, rev}`）、`gitDiff`、`ignore`（`{path, error}`）、`files`（元素 `{path, oldPath, status, added, deleted, lowAttention}`，`status` 为单字符，零状态按 `M`）、`scope`（`{key, kind}`，不可用时为空串）、`store`（`{path, available, error}`）、`comments`（`{total, open, resolved, outdated, files}`，`files` 元素 `{path, total, open, resolved, outdated}`）。

#### Scenario: 无评论时的 comments 字段
- **WHEN** 当前 scope 没有评论运行 `--debug-diff --json`
- **THEN** `comments` 存在且 `total`/`open`/`resolved`/`outdated` 均为 0，`files` 为 `[]`

#### Scenario: 评论计数与分文件统计
- **WHEN** 当前 scope 有 2 条评论（1 open、1 resolved）运行 `--debug-diff --json`
- **THEN** `comments.total=2`、`open=1`、`resolved=1`、`outdated=0`，`comments.files` 按路径给出各文件分项计数

#### Scenario: store 不可用与评论读取失败
- **WHEN** store 无法打开，或 store 可打开但读取评论失败
- **THEN** 前者输出 `store.available=false` 与非空 `error`、不包含 `comments` 字段且退出码 0；后者 `comments` 只含 `error` 字段且退出码 0
