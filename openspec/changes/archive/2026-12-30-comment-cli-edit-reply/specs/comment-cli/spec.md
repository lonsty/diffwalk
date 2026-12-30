# Spec Delta

## ADDED Requirements

## MODIFIED Requirements

### Requirement: comment edit 子命令编辑根消息

`diffwalk comment edit <id> --as NAME --message TEXT|-` SHALL 原地替换评论根消息（seq 1）正文并保留评论 id、路径与行锚点、所有回复消息、resolved 状态与原作者；`--message -` 从标准输入读取正文（与 `reply` 一致），`TrimSpace` 后为空的正文 MUST 以退出码 2 失败；缺少 `--as`、缺少 `--message` 或位置参数不是恰好一个 ID MUST 以退出码 2 失败；未知 ID MUST 以退出码 1 失败并在标准错误点名该 ID；成功时标准输出 `edited <id> (message N, open|resolved)`（N 为本次编辑的消息序号，根消息为 1）且退出码 0；不带 `--seq` 或 `--seq 1` 时只编辑根消息不改回复，并刷新范围的 `updatedAt`。

#### Scenario: 编辑保留线程与状态
- **WHEN** 评论有一条根消息和一条回复，用户运行 `diffwalk comment edit <id> --as Claude --message "clarified"`
- **THEN** 根消息正文变为 `clarified`，回复与 id/锚点/resolved 状态不变，标准输出含 `edited <id>` 与 `(message 1, open)`，退出码 0

#### Scenario: 从标准输入编辑
- **WHEN** 用户通过管道向 `diffwalk comment edit <id> --as Claude --message -` 输入多行正文
- **THEN** 根消息正文为去首尾空白的 stdin 内容，退出码 0

#### Scenario: 参数与未知 ID 错误
- **WHEN** 用户省略 `--as`/`--message`、传入空白正文或未知 ID
- **THEN** 前三者退出码 2 并说明缺失项；未知 ID 退出码 1 且标准错误含 `not found`

## ADDED Requirements

### Requirement: comment edit 支持 --seq 编辑指定回复消息
`diffwalk comment edit <id> --as NAME --message TEXT|- [--seq N]` SHALL 在给出 `--seq N`（N >= 2）时替换该评论线程中序号为 N 的回复正文，同时保留根消息、其它回复、消息作者与时间、评论 id、锚点与 resolved 状态；不传 `--seq` 或 `--seq 1` MUST 继续保持原有根消息编辑行为。`--seq` 值非正整数、缺值或显式空值 MUST 以退出码 2 失败；`--seq` 大于线程当前消息数时 MUST 以退出码 2 失败并指出该评论没有该序号的消息；评论 id 不存在仍 MUST 以退出码 1 失败并点名该 id。成功时文本输出 MUST 为 `edited <id> (message N, open|resolved)`（N 为本次编辑的消息序号）并刷新消息与范围的更新时间。

#### Scenario: 编辑回复消息
- **WHEN** 评论有一条根消息（ann）和一条回复（Claude），用户运行 `diffwalk comment edit <id> --seq 2 --as Claude --message "fixed typo"`
- **THEN** 回复正文变为 `fixed typo`，根消息、id、锚点与作者不变，退出码 0，输出含 `edited <id>` 与 `(message 2, open)`

#### Scenario: 非法或越界序号
- **WHEN** 用户运行 `diffwalk comment edit <id> --seq 0`、`--seq abc`、`--seq=` 或 `--seq 9`（线程只有 2 条消息）
- **THEN** 均以退出码 2 失败，越界时标准错误说明该评论没有该序号的消息

### Requirement: export 头部 edit 提示含 --seq 选项

`diffwalk comment export`（及 TUI `y` 复制、`comments.md` 副本、Claude 会话发送）复用的 `comment.Format` 范围头 MUST 包含 `edit with: diffwalk comment edit <id> [--seq N] --as Claude --message <text>` 提示行，表明可原地编辑根消息或指定序号的回复消息；其余提示行与正文格式保持不变。

#### Scenario: 导出头部 edit 提示带 --seq
- **WHEN** 用户运行 `diffwalk comment export` 或查看 `.git/diffwalk/comments.md`
- **THEN** 范围头含 `edit with: diffwalk comment edit <id> [--seq N] --as Claude --message <text>` 行

### Requirement: comment edit 与 reply 支持 --json 输出
`diffwalk comment edit` 与 `diffwalk comment reply` SHALL 接受 `--json`，成功时向标准输出输出与 `diffwalk comment show <id> --json` 同构的单个评论对象（包含更新后的全部消息、resolved 状态、`scope` 以及按当前工作树派生的 `outdated`/`outdatedUnknown`），退出码 0；不给 `--json` 时文本输出 MUST 保持不变；`--json` 与参数/查找错误时的退出码 MUST 与文本模式一致。

#### Scenario: edit --json 输出完整线程
- **WHEN** 用户运行 `diffwalk comment edit <id> --as Claude --message "new root" --json`
- **THEN** 输出可解析为评论对象，`id`/`path`/`new`/`old`/`messages`/`resolved`/`scope` 字段齐全，`messages[0].body` 为新正文

#### Scenario: reply --json 输出完整线程
- **WHEN** 用户运行 `diffwalk comment reply <id> --as Claude --message "ok" --resolve --json`
- **THEN** 输出可解析为评论对象，包含新回复且 `resolved` 为 true
