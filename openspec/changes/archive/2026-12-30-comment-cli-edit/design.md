# Design

- 新 `func (c *commentCLI) cmdEdit(args []string) int`：
  - `parseFlags(args, []string{"as", "message"}, nil)`。
  - `len(pf.pos) != 1` → `diffwalk comment edit: need exactly one comment id`，退出码 2。
  - `requireActor(c, pf)` 校验 `--as`（source 固定 claude，与 reply/resolve 一致）。
  - `--message` 缺失 → `diffwalk comment edit: --message is required` 退出码 2；值为 `-` 时 `io.ReadAll(c.stdin)`；`strings.TrimSpace` 后为空 → `diffwalk comment edit: comment message is empty` 退出码 2。
  - `openRepoDB()` 失败退出码 1（与其它命令一致）。
  - `db.UpdateRoot(id, body)`：把 messages 表 seq=1 的 body 替换为 body，comments.updated_at 更新并 `touchScopeTx`；未知 id 返回 `ErrCommentNotFound`，走 `c.failLookup(err, id)`（退出码 1 并点名 id）。
  - 成功文本：`edited <id> (message <len(cm.Messages)>, open|resolved)`；resolved 时状态字符串与 `cmdReply` 相同（`resolved`）。
- 帮助文本：`commentUsage` 增加 edit 行与说明；`main.go` usageHead 的 `comment <...>` 列表加入 `edit`；README 命令行块和 bullet 增加 edit 说明（仅根消息、`--message -` stdin、空消息拒绝、保留线程与状态）。
- 测试（`cmd/diffwalk/comment_test.go` 追加 `TestCommentCLIEdit`）：
  - 多消息线程：先 reply 再 edit 根消息，`show --json` 验证根 body 改变、回复数量与内容不变、id/锚点/author/resolved 保留；
  - `--message -` 读 stdin；
  - 缺 `--as`、缺 `--message`、空白消息、`--message ""`、多余位置参数退出码 2；
  - 未知 id 退出码 1 且 stderr 含 `not found`；
  - resolved 状态文本输出 `resolved`；
  - 编辑后 `scopes` 的 `updatedAt` 前进（范围活动刷新）。

## Review 修正

- 导出头增加 `edit with:` 提示行（位于 `reply with` 与 `resolve with` 之间），同步更新 `internal/comment/export_test.go` 精确期望、README 示例与 exported hint 描述。
- `UpdateRoot` 改为在事务内用 `getCommentTx(tx, id)` 读回（与 `SetResolvedMany` 一致），避免提交后被并发删除导致已成功编辑却返回 not found；`inTx` 内的读回共享同一连接，避免 `SetMaxOpenConns(1)` 死锁。
- README 的 `--as` bullet 区分 `reply`/`resolve`/`reopen` 记录 `--as` 身份与 `edit` 保留原根消息作者/source；`--message -` 说明改为适用于 reply 与 edit。
- 测试中后续 `show --json` 调用检查退出码与 `json.Unmarshal` 错误。
