# Proposal: comment edit 支持 --seq 编辑回复消息，并增加 comment reply/edit 的 --json 输出

## Why

`comment edit` 目前只能改根消息（seq 1），回复写错时 agent 只能删掉整条线程重建（丢失 id、锚点与历史）。成熟评审工具（GitHub review comments 的 edit、Gerrit 的 comment update）都允许编辑单条回复。同时 `reply`/`edit` 目前只有文本输出，脚本化 agent 需要解析文本才能拿到更新后的消息数与状态，而 `list`/`show`/`add`/`move`/`resolve` 都已有 `--json`。

## What Changes

- `comment edit <id> --seq N --as NAME --message TEXT|-` 编辑指定序号的回复消息（seq >= 2）；不给 `--seq` 时保持现状编辑根消息（seq 1）。`--seq 1` 等价于根消息编辑；`--seq` 非正整数或空值以退出码 2 失败；序号大于线程消息数以退出码 2 失败并说明当前消息数；`--message -` 仍从 stdin 读取；正文 TrimSpace 后为空退出码 2。
- `edit` 与 `reply` 新增 `--json`：输出与 `show --json` 相同的单个评论对象（`cliComment`），文本输出保持不变。
- `store` 新增 `UpdateMessage(id string, seq int, body string) (comment.Comment, error)`：单事务校验评论存在与消息存在（缺失返回 `ErrCommentNotFound`），更新 `messages.body`，刷新 comments.updated_at 与 scope 活动时间。
- usage/README/`openspec/specs/comment-cli/spec.md` 增补；测试 `TestCommentCLIEditReply`（编辑回复、保留根与其它回复、seq 越界、seq 非法、stdin、--json）与 `store` 的 `UpdateMessage` 测试。

## Assumptions

- 回复编辑不改变作者、时间与 seq，也不改变根消息作者语义；`edit` 仍只要求 `--as`（写权限身份），与根消息编辑一致。
- `--seq` 仅接受十进制正整数；`--seq 1` 与不传等价（都走 `UpdateRoot`）。
