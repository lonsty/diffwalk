# Design

## Context

见 `proposal.md` 的 Why。`LoadComments(scope)` 先 `SELECT` 全范围的 `comments`，再对 `list` 中每条调用 `d.messages(c.ID)` 查询 `messages`。`GetComment` 的单条路径与此无关。

## Goals / Non-Goals

**Goals:**

- 范围读取的查询次数从 1 + N 降为固定常数（评论一次 + 消息一次）。
- 输出与逐条查询完全一致（含消息顺序、空消息、错误容错）。

**Non-Goals:**

- 不改 schema、索引与写入事务。
- 不改 `GetComment` 的单条读取。

## Decisions

- 决定：新增 `messagesByScope(scope)`（或与 `comments` 查询一致的过滤条件）：`SELECT m.comment_id, m.seq, m.author, m.source, m.body, m.created_at FROM messages m JOIN comments c ON c.id = m.comment_id WHERE c.repo_key=? AND c.scope_key=? ORDER BY m.comment_id, m.seq`，扫描后构建 `map[string][]comment.Message`；`LoadComments` 装配时按 `c.ID` 取消息切片。若某条评论无消息行，`map` 缺失即返回 nil 切片，与当前 `messages()` 返回空片段的语义一致。
- 直接 JOIN 可借助 `comments_scope` 索引过滤范围；也可用 `IN (...)`，但 JOIN 无需拼参数列表且更简单。
- 备选：保留 `messages()` 但加预取缓存 → 仍是一条评论一次查询；JOIN 更直接。

## Risks / Trade-offs

- [大范围一次取回全部消息内存占用] → 当前本就是一次性读入全部评论线程，消息合并只改变查询次数不改变量级。
- [消息列名与扫描顺序] → 复用 `messages()` 的列与 `fromMillis` 转换逻辑，保持字段语义一致。

## Open Questions

（无）
