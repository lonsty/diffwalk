# Design: reply/edit --dry-run 预览

## 决策

- 与既有 dry-run 一致：只读打开 `openRepoDBReadOnly()`，校验路径复用真实逻辑前置条件；不调用 `AddReply`/`AddReplies`/`UpdateRoot`/`UpdateMessage`/`EditMessages`。
- 文本动词统一用 `would reply` / `would be edited`？为与真实行格式保持前缀可读：
  - reply 单条真实：`replied to <id> (message <N>, <status>)`；预览：`<id> would reply (message <N>, <status>)`。
  - reply 批量预览：每条 `<id> would reply (message <N>, <status>)`（按输入顺序，同 id 多行 seq 递增）。
  - edit 单条真实：`edited <id> (message <N>, <status>)`；预览：`<id> would be edited (message <N>, <status>)`。
  - edit 批量预览：每条 `<id> would be edited (message <N>, <status>)`。
- `status`：`open`/`resolved` 按当前状态叠加 --resolve/--reopen 得出（reply），edit 保持原 resolved 状态。
- `--json`：模拟后的 `comment.Comment` 传给 `encodeCLIComment`（单条）或 `encodeCLIComments`（批量），outdated 与 `show --json` 一致；reply 预览附加 `Message{Seq: next, Author: actor.Name, Source: actor.Source, Body: body}`；edit 预览替换对应 seq 的 Body。
- 批量 reply 同 id 多行：模拟时每条在上一条模拟结果的基础上追加 seq（`max(seq)+1`），与真实 `AddReplies` 一致。
- 错误文案与退出码和真实路径一致：reply/edit 单条未知 id 退出 1；edit seq 不存在退出 2；批量缺失评论或 seq 退出 1，带 `line N:` 与 `nothing …` 文案。

## 取舍

- 预览不分配真实 id/时间戳：reply 预览消息不设 CreatedAt（JSON 序列化后为空字符串）；模拟 resolve/reopen 时清空 ResolvedAt/UpdatedAt 避免保留旧的解决时间导致与 resolvedBy 不一致。edit 批量模拟每行先复制 Messages 切片，早前行不被后续行改写。
