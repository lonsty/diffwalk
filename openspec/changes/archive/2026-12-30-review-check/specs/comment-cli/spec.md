# Spec Delta

## ADDED Requirements

### Requirement: comment review --check 退出码门禁

`diffwalk comment review --check` SHALL 按审阅完成度设置退出码：未读文件数为 0 且未解决评论数（open + outdated，过滤后，含已离开变更列表文件上的评论）为 0 时退出码 0，否则退出码 1；已 resolved 的 outdated 评论仍计入 pending（需 delete 或 move 重新锚定）；输出内容与不带 `--check` 时相同（文本/`--json`/`--markdown` 不改变既有字段或行），只追加以下内容：文本模式在文件行（或 `no files` 行）之后追加一行 `check   : ok`（通过）或 `check   : pending (N unreviewed, M open, K outdated)`（未通过）；`--json` 输出对象增加 `check` 字段 `{ok, unreviewed, open, outdated}`（open/outdated 为门禁计数）。过滤参数只影响 open/outdated 计数，未读文件数 MUST 始终覆盖全部变更文件。命令 MUST 只读。

#### Scenario: 全部已读且无未解决评论通过
- **WHEN** 当前范围全部变更文件已标记已读且没有 open/outdated 评论，用户运行 `diffwalk comment review --check`
- **THEN** 退出码 0，输出末尾含 `check   : ok`；`--json` 中 `check.ok` 为 true、`unreviewed`/`open`/`outdated` 均为 0

#### Scenario: 存在未读文件或未解决评论失败
- **WHEN** 当前范围有 1 个未读文件和 1 条 open 评论，用户运行 `diffwalk comment review --check`
- **THEN** 退出码 1，输出含 `check   : pending (1 unreviewed, 1 open, 0 outdated)`；`--json` 中 `check.ok` 为 false 且计数对应

#### Scenario: outdated 评论计入未解决
- **WHEN** 当前范围全部已读但有一条 outdated 评论，用户运行 `diffwalk comment review --check --json`
- **THEN** 退出码 1，`check.open` 为 0、`check.outdated` 为 1、`check.ok` 为 false

#### Scenario: 离开变更列表的评论仍计入门禁
- **WHEN** a.txt 上有评论，随后 a.txt 被还原离开变更列表且其余文件全部已读，用户运行 `diffwalk comment review --check`
- **THEN** 退出码 1，`check` 计数含该评论（其状态为 outdated 或 open），不会通过

### Requirement: comment review --check 与模式/过滤的交互

`--check` MUST 可与 `--json` 和 `--markdown` 同用，不改变二者的报告正文（Markdown 不追加 check 行，JSON 仅追加 `check` 字段）；不带 `--check` 时文本/JSON/Markdown 输出字节不变。`--check` 为布尔标志，不接受值（`--check=...` 或后跟值仍按既有参数解析规则处理，未知标志退出码 2）。空变更范围（0 文件、0 评论）在 `--check` 下退出码 0；过滤（`--status`/`--path`/`--author`/`--text`/`--since`/`--until`）只作用于 open/outdated 计数，不影响未读文件数。`--check` 只读，数据库不存在时不创建。

#### Scenario: markdown 与 check
- **WHEN** 当前范围全部已读且无评论，用户运行 `diffwalk comment review --check --markdown`
- **THEN** 退出码 0，报告不含 `check` 行

#### Scenario: 空范围通过
- **WHEN** base 与 head 相同（无变更文件），用户运行 `diffwalk comment review --check`
- **THEN** 退出码 0，输出含 `check   : ok`

#### Scenario: 过滤不影响未读文件数
- **WHEN** 有 2 个未读文件和 1 条 open 评论（在 a.txt），用户运行 `diffwalk comment review --check --path b.txt`
- **THEN** 退出码 1，`check.open` 为 0、`check.unreviewed` 为 2

#### Scenario: 不带 --check 时输出不变
- **WHEN** 用户运行 `diffwalk comment review` 与 `diffwalk comment review --json`
- **THEN** 输出不含 `check   :` 行且 JSON 不含 `check` 字段，退出码 0（即使存在未读文件）
