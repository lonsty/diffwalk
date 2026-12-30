# Proposal: comment CLI 删除单条回复消息（delete --seq N）

## Why

第 179 轮让 `comment edit --seq N` 可以修改指定回复，但回复仍无法删除；agent 写错一条回复或需要撤回时只能整条删除评论线程（破坏根消息、其它回复和 resolved 状态）。成熟评论系统（GitHub PR review comments）都允许单独编辑和删除一条 review comment。store 已有 `UpdateMessage` 的序号语义，补上对称的 `DeleteMessage` 是最小完整闭环。

## What Changes

- `internal/store/store.go`：新增 `DeleteMessage(id string, seq int) (comment.Comment, error)`：同一事务内校验评论存在（缺评论 `ErrCommentNotFound`）、禁止删除根消息（`seq == 1` 返回 `*RootMessageDeleteError` 或明确错误类型，退出码 2 语义由 CLI 决定）、校验 `seq < 2` 或超过线程消息数（`*MessageNotFoundError` 复用），删除该 rows，刷新 `comments.updated_at` 与 scope 活动时间，事务内回读返回剩余线程；消息 seq 保持原值不重排（与 UpdateMessage 一致，seq 是稳定序号）。
- `cmd/diffwalk/comment.go`：`cmdDelete` 增加 `--seq N` 模式：`diffwalk comment delete <id> --seq N --as NAME [--json]` 删除 N >= 2 的回复消息，保留根消息与其它回复、作者、resolved 状态；`--seq` 与 `--all`、多 ID、`--dry-run`、过滤 flags 互斥（退出码 2）；缺 `--as` 退出码 2；`--seq 1`、`--seq 0`、非数字、空白退出码 2 并提示不能删除根消息（根消息删除请删除整条评论）；`seq` 越界退出码 2 并复用现有 `MessageNotFoundError` 文案（`comment <id> has no message N (thread has M messages)`）；未知 id 退出码 1 点名；成功文本 `deleted <id> (message N, <K> messages)`（或 `deleted <id> message N (K remaining)`）——采用清晰格式并在 README/spec 固定；`--json` 输出更新后的评论对象（与 show --json 同构，复用 `encodeCLIComment`）。
- 导出头部 `comment.Format` 的提示行相应补充删除消息提示 `delete with: diffwalk comment delete <id> --seq N --as Claude`（与 edit --seq 行并列；同步改 export_test.go 与 README 的 export 字段列表）。
- 文档：`commentUsage`、README Comment CLI 段（delete 条目 + edit 段说明）、主 spec comment-cli 新 requirement 与 export 头部提示更新。
- 测试：store `TestDeleteMessage`（删中间/最后回复、seq 不重排、根消息拒绝、越界 MessageNotFoundError、未知评论 ErrCommentNotFound、updated_at/scope 活动时间刷新）；CLI `TestCommentCLIDeleteMessage`（文本/JSON、互斥 flags、错误码、回复序号保留、resolved 保留、scope 活动时间）；export 头部提示更新断言。

## Assumptions

- 用户不可达，自行决定：删除回复不重排 seq（历史 seq 稳定，`show` 仍按 seq 升序显示剩余消息），删除最后一条回复后线程消息数可为 1（只剩根消息）。
- 只动 store + comment CLI + export 提示 + 文档，不触碰 TUI；默认行为（整条 delete）保持不变。
