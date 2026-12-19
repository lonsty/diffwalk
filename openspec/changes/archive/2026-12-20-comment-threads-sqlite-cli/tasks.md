# Tasks

## 1. 依赖与存储基础

- [x] 1.1 在 `go.mod` 引入 `modernc.org/sqlite`，验证 `go build ./...` 与 `go test ./internal/comment` 通过
- [x] 1.2 在 `internal/git` 增加 `CommonDir()`、`UserIdentity()`（`user.name` → `user.email` → `$USER`），单元测试覆盖回退顺序与 worktree 共享 common dir
- [x] 1.3 新建 `internal/store`：`Open()`（`$DIFFWALK_HOME`/`~/.diffwalk/diffwalk.db`，WAL、busy_timeout、foreign_keys）、schema 建表与仓库注册，测试验证首次创建目录/文件、`DIFFWALK_HOME` 覆盖与不同仓库隔离

## 2. 评论线程领域模型与 ID

- [x] 2.1 改造 `internal/comment`：`Message`、`Comment` 线程字段（author/source/createdAt 等，删除 `Text`）、`Source`、`ValidID` 改为 `c`+8 位 base32、删除 `IDNum`/`SortedIDs` 数字排序并提供按创建时间的稳定排序，单元测试覆盖 ID 校验与排序
- [x] 2.2 更新 `comment.Format`：线程全部消息与作者、CLI `reply/resolve` 提示行、已解决跳过，`internal/comment/export_test.go` 验证新格式
- [x] 2.3 `internal/comment` 的 `ComputeOutdated`/`Count`/`AnchorKey` 等适配线程模型，现有领域测试通过并补充线程场景

## 3. SQLite 存储读写

- [x] 3.1 在 `internal/store` 实现仓库/范围/审阅标记读写（`LoadMarks`、`SaveMarks`、`RecordBase`、`MetaBase`、范围列表），替代 `.git/diffwalk/state.json`，测试覆盖多 MR 共存、基线持久化与指纹过滤
- [x] 3.2 实现评论线程事务操作：创建（评论+根消息）、编辑根消息、追加回复、解决/重新打开（记 solved 字段与清空）、删除级联、重新挂载（保留消息与 ID）、按范围加载与按 ID 查询，测试覆盖每项与跨仓库拒绝
- [x] 3.3 实现随机 ID 生成与主键冲突重试，测试验证格式、删除不复用与并发创建产生不同 ID
- [x] 3.4 并发测试：多 goroutine/多连接同时写同一范围评论、回复与审阅标记，验证无 `database locked` 失败、无覆盖丢失（`-race`）

## 4. CLI comment 子命令

- [x] 4.1 在 `cmd/diffwalk` 实现子命令分发与 `comment list|show|reply|resolve|reopen|delete` 参数解析（`--as` 必填、`--message -` 读 stdin、`--resolve/--reopen` 互斥、`--json`、`--scope`），测试覆盖用法错误与退出码
- [x] 4.2 实现默认范围推导（`DIFFWALK_BASE`/`AutoBase`、`DIFFWALK_COMPARE`、`reviewIdentity`）与 `--base/--target/--compare` 覆盖；实现 `list` 文本与 JSON 输出、`show` 输出，测试验证与 TUI 同范围的评论集一致及 JSON 字段完整
- [x] 4.3 端到端 CLI 测试：创建评论后 `reply --resolve` 使线程含两条消息且 resolved_by/source 正确；`--as` 缺失失败；空消息与互斥标志失败；`list`/`show` 不修改数据库；跨仓库 ID 失败

## 5. TUI 接入 SQLite 与线程展示

- [x] 5.1 删除 `internal/ui/store.go` 的 JSON `ReviewStore` 与旧 `c<N>` ID 逻辑，model 改用 `internal/store`；`New()` 读取 `git.UserIdentity()` 作为 `actor`；调整 `setComment`/`persistComments`/重挂载/删除/解决路径为事务调用并在写操作前重读当前范围，更新并补全 `internal/ui/comment_store_test.go`、`store_test.go`、`mr_identity_test.go`
- [x] 5.2 更新 diff 页卡片渲染（`comment_card.go`）：标题 ID/位置/作者或解决人，正文按消息显示作者与正文，折叠摘要含消息数，高度与换行按全部消息计算，更新 `chrome_test.go`/`comment_counts_test.go` 与新增线程卡片测试
- [x] 5.3 实现回复键 `a` 与回复编辑器模式（`comment_editor.go`、`keymap.go` 新增 `diff-reply` 与编辑器回复条目、`modal.go`/页面声明），空回复不追加、保存追加消息记录 `actor`、输入隔离与鼠标让出复用；更新 `keymap_test.go`/`help_search_test.go` 与新增回复测试
- [x] 5.4 更新导出/发送（`comment_export.go`、`claude_sessions.go`）使用新线程格式与 CLI 提示，更新 `comment_export_test.go`/`claude_sessions.go` 测试
- [x] 5.5 并发行为测试：TUI 在 CLI 写入回复与解决后执行编辑/刷新，验证重读后线程含回复、解决状态不被陈旧快照覆盖

## 6. 文档与规格

- [x] 6.1 更新 README：持久化位置（`~/.diffwalk/diffwalk.db`、`DIFFWALK_HOME`）、线程卡片与回复键、解决人、CLI `comment` 子命令与示例、导出格式与 CLI 提示；核对 `--help` 与帮助页文案来自键位表
- [x] 6.2 检查 `internal/comment` 与 `internal/store` 依赖不引入终端 UI 库，运行 `gofmt -l .`、`go vet ./...`、`go vet -tags preview ./...`、`go test -race ./...` 与两个 build 全部通过

## Workflow follow-up

- 按 `solo-project-workflow` 执行 `/code-review`、修复发现并补齐回归测试，再重跑 CI。
- 归档 `comment-threads-sqlite-cli` 后 squash 合并到 master 并清理 worktree。
