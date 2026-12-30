# Proposal: comment CLI 增加 edit 子命令编辑评论根消息

## Why

TUI 里可以在评论编辑器中修改已有评论的根消息（保存后调用 `UpdateRoot`），但 `diffwalk comment` 目前只有 reply/resolve/reopen/delete，没有编辑入口：评审者让 agent 修正评论措辞、补充说明或纠正笔误时，agent 只能 delete 后重新创建（丢失 id、锚点、线程和 resolved 状态）或追加 reply。成熟评审工具（GitHub/Gerrit CLI、`gh` 等）都允许作者/代理原地编辑评论正文，同时保留 id、线程与状态。

## What Changes

- `cmd/diffwalk/comment.go` 新增 `edit <id> --as NAME --message TEXT|-` 子命令：复用 `db.UpdateRoot(id, body)` 替换根消息（seq 1）正文，保留 id、锚点、线程回复与 resolved 状态；`--message -` 从标准输入读取（与 `reply` 一致），`TrimSpace` 后为空以退出码 2 拒绝；缺 `--as` 退出码 2；未知 id 以退出码 1 命名该 id；不接受编辑回复消息（与 TUI "existing replies cannot be edited" 一致，回复请新增 reply）。
- 输出 `edited <id> (message N, open|resolved)`，与 `reply` 的成功行风格一致（`replied to <id> (message N, status)`）。
- `comment.Format` 导出范围头增加 `edit with: diffwalk comment edit <id> --as Claude --message <text>` 提示行，让 agent 从导出文本发现 edit。
- 更新 `commentUsage`、`main.go` 顶层 usage 子命令列表与 README `Comment CLI` / 导出示例段落。
- 不改变存储 schema、`UpdateRoot` 语义或其它子命令。

## Assumptions

- 编辑不改变原评论作者与 source（与 TUI 编辑一致）；`UpdateRoot` 已更新 `updated_at` 并 `touchScopeTx` 刷新范围 `updatedAt`。
- 仅支持编辑根消息；后续若要编辑任意消息需另增 store API 与索引语义，本轮不做。
