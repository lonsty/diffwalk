# Spec Delta

## MODIFIED Requirements

### Requirement: 列表与详情输出
`diffwalk comment list` 默认 MUST 以人类可读格式输出当前范围的评论线程：每条评论一行或多行包含 ID、状态（open/resolved/outdated/active 派生状态与 outdated 标记）、路径与行锚点、作者、正文摘要与回复数量，消息数量 MUST 使用正确的单复数（1 条为 `1 message`，多条为 `N messages`）；`--json` MUST 输出机器可读 JSON 数组，包含每条评论的 ID、路径、旧/新行号、引用、blob、resolved、解决人及来源与时间、作者、来源、创建/更新时间、derived outdated 状态以及全部消息（序号、作者、来源、正文、时间）。`diffwalk comment show <id>` 默认输出单条线程的完整消息与状态，`--json` 输出单个对象。列表与详情 MUST NOT 修改数据库。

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
- **THEN** 输出该评论的状态、锚点、解决人与全部消息及作者

#### Scenario: list 不修改数据库
- **WHEN** 用户只运行 `diffwalk comment list` 或 `show`
- **THEN** 数据库内容不变，不写入任何时间戳或状态
