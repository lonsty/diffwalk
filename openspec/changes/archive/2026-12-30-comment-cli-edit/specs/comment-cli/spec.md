# Spec Delta

## ADDED Requirements

### Requirement: comment edit 子命令编辑根消息

`diffwalk comment edit <id> --as NAME --message TEXT|-` SHALL 原地替换评论根消息（seq 1）正文并保留评论 id、路径与行锚点、所有回复消息、resolved 状态与原作者；`--message -` 从标准输入读取正文（与 `reply` 一致），`TrimSpace` 后为空的正文 MUST 以退出码 2 失败；缺少 `--as`、缺少 `--message` 或位置参数不是恰好一个 ID MUST 以退出码 2 失败；未知 ID MUST 以退出码 1 失败并在标准错误点名该 ID；成功时标准输出 `edited <id> (message N, open|resolved)` 且退出码 0；编辑 MUST NOT 修改回复消息（回复不可编辑，追加请用 `reply`），并刷新范围的 `updatedAt`。

#### Scenario: 编辑保留线程与状态
- **WHEN** 评论有一条根消息和一条回复，用户运行 `diffwalk comment edit <id> --as Claude --message "clarified"`
- **THEN** 根消息正文变为 `clarified`，回复与 id/锚点/resolved 状态不变，标准输出含 `edited <id>` 与消息数，退出码 0

#### Scenario: 从标准输入编辑
- **WHEN** 用户通过管道向 `diffwalk comment edit <id> --as Claude --message -` 输入多行正文
- **THEN** 根消息正文为去首尾空白的 stdin 内容，退出码 0

#### Scenario: 参数与未知 ID 错误
- **WHEN** 用户省略 `--as`/`--message`、传入空白正文或未知 ID
- **THEN** 前三者退出码 2 并说明缺失项；未知 ID 退出码 1 且标准错误含 `not found`

### Requirement: export 头部包含 edit 命令提示

`diffwalk comment export`（及 TUI `y` 复制、`comments.md` 副本、Claude 会话发送）复用的 `comment.Format` 范围头 SHALL 在 `reply with` 与 `resolve with` 之间包含 `edit with: diffwalk comment edit <id> --as Claude --message <text>` 提示行，让收到导出的 agent 知道可以原地编辑根消息而不必删除重建或追加回复；其余提示行（`list with`/`reply with`/`resolve with`/`leave open`）与正文格式保持不变。

#### Scenario: 导出头部含编辑提示
- **WHEN** 用户运行 `diffwalk comment export` 或查看 `.git/diffwalk/comments.md`
- **THEN** 范围头依次包含 `list with`（有范围键时）、`reply with`、`edit with`、`resolve with`、`leave open` 提示行
