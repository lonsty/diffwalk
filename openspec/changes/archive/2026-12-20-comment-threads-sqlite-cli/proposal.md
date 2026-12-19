# Proposal

## Why

当前评论只存在 `.git/diffwalk/state.json` 一个 JSON 文件里，且只有单条正文：每次修改整体重写文件，运行中的 TUI 与 CLI/agent 进程并发写入会互相覆盖；agent 收到评论后只能读 `comments.md`，没有办法回复、解决或保持线程状态；评论也没有作者与解决人记录，无法区分人工与 agent 操作。

## What Changes

- 评论与审阅标记存储从 `.git/diffwalk/state.json` 迁移到全局 SQLite 数据库 `~/.diffwalk/diffwalk.db`（`$DIFFWALK_HOME` 可覆盖），支持多进程并发读写。**BREAKING**：不迁移旧数据、不读取旧 JSON，旧文件与旧 ID 规则整体删除。
- 评论改为线程模型：评论 ID 全局唯一且不复用（不再使用 `c<N>` 序列）；根评论有第一条消息，回复作为同一线程追加消息；解决/重新打开记录当前解决人、来源与时间。
- 记录评论人：TUI 人工操作使用 `git config user.name`（缺省回退 `user.email`、`$USER`）；CLI 操作必须携带 `--as <name>`（如 `--as Claude`），并记录来源（`human` / `claude`）。
- 新增 `diffwalk comment` CLI 子命令：列出当前范围的评论线程、查看单条线程、回复（可同时解决/重新打开）、解决、重新打开、删除。agent 用 `--as Claude` 调用，默认作用于当前工作树推导出的 MR/范围，也可 `--scope` 显式指定。
- TUI：评论卡片展示线程（作者、正文、回复与解决人）；新增回复键打开回复编辑器（与评论编辑器共用内联编辑框，在回复编辑中保存追加消息而非替换正文）；TUI 每次评论写操作前从 SQLite 重读当前范围，刷新键 `r` 也会重读，运行中 TUI 可看到 CLI 的回复与解决。
- 导出 `comments.md` / 发送给 Claude 会话的 Markdown 包含线程全部消息与作者，并在头部附带 `diffwalk comment` CLI 用法提示与评论 ID。
- CLI 模式以 `--as` 作为作者并记录来源 `claude`；TUI 模式来源为 `human`。旧 `c<N>` ID 校验、数字排序逻辑删除，新 ID 使用 `c` 前缀 + 8 位随机 base32（如 `c7k2m6qxa`），主键唯一约束保证不复用。

## Capabilities

### New Capabilities

- `comment-cli`: `diffwalk comment` 命令行子命令集（list/show/reply/resolve/reopen/delete）、作者与来源规则、范围推导与 `--scope` 覆盖、JSON 输出与退出码。
- `comment-storage`: 全局 SQLite 数据库（`~/.diffwalk/diffwalk.db`）的表结构、仓库身份（git common dir）、全局唯一评论 ID、多进程并发与 TUI 写前重读、数据位置覆盖。

### Modified Capabilities

- `comment-domain`: 评论模型由单条正文改为线程（根评论 + 消息 + 作者/来源/时间 + 解决人），ID 规则改为不透明全局唯一 ID，导出 Markdown 包含线程与 CLI 提示。
- `review-comments`: 评论创建记录作者与来源，支持回复线程展示与回复编辑器，解决记录解决人/来源/时间，持久化改由 SQLite 存储层完成；计数、outdated 判定、重新挂载、删除在消息与线程模型上保持既有语义。
- `review-state`: 审阅标记从 `state.json` 移入同一 SQLite 数据库，按仓库、范围、路径、指纹存储；状态文件隔离与持久化要求改述为数据库存储。
- `terminal-ui`: 新增回复键位与评论卡片线程渲染、回复编辑器模态与键位表条目，评论编辑器让出鼠标等既有行为扩展到回复。
- `claude-session-send`: 发送给 Claude 会话的 Markdown 包含线程消息与作者，并提示 agent 使用 `diffwalk comment reply/resolve --as Claude`。

## Impact

- `internal/comment`：线程模型、ID 校验、计数与导出格式。
- 新包 `internal/store`（SQLite 连接、schema、读写与事务）；`internal/ui/store.go` 的 `ReviewStore` 删除或改为对 `internal/store` 的薄封装。
- `internal/git`：读取 git 用户配置（`user.name`/`user.email`）与 common dir 身份。
- `internal/ui/comment*.go`、`model.go`、`keymap.go`、`comment_card.go`、`comment_editor.go`：线程展示、回复编辑器、写前重读。
- `cmd/diffwalk/main.go`：子命令分发与 `comment` 命令实现。
- 依赖新增 `modernc.org/sqlite`（纯 Go，无 CGO）。
- 规格 `comment-domain`、`review-comments`、`review-state`、`terminal-ui`、`claude-session-send` 更新，新增 `comment-cli`、`comment-storage`；README 持久化、导出与键位章节更新。
