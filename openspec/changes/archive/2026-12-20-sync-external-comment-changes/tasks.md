# Tasks

## 1. 已持久化评论集合

- [x] 1.1 在 `internal/ui/model.go` 的 `commentState` 增加已加载/已持久化 ID 集合，并在 `applyReloadResult`、store 可用性合并处初始化/同步
- [x] 1.2 修改 `internal/ui/comment.go` 的 `rereadComments`：数据库返回评论为准，不再复活已加载但已删除的评论；仅保留非持久化会话评论；写入口（`applyCreate`/`applyEditRoot`/`applyDelete`/`addReply`）维护集合
- [x] 1.3 增加单元测试：CLI 删除评论后 TUI `rereadComments`/`r` 不再显示；store 不可用的会话评论在重读时保留

## 2. outdated 模式重校验

- [x] 2.1 在 `internal/ui/comment_outdated.go` 增加重读后校验 `reattachID` 的辅助并在按键/鼠标/重读路径调用：当前评论不存在时自动选下一条或退出，清理失效 pre-attach
- [x] 2.2 增加测试：模式打开时外部删除当前评论，下一次按键自动前进/退出；外部新增 outdated 评论可被循环选中

## 3. 验证

- [x] 3.1 运行 `gofmt -l .`、`go vet ./...`、`go test ./...` 并修复回归；确认外部新增评论在 diff 重载后按 active/outdated 判定

## Workflow follow-up

- 按 `solo-project-workflow` 执行 `/code-review`、修复发现并补齐回归测试，再重跑 CI。
- 归档 `sync-external-comment-changes` 后 squash 合并到 master 并清理 worktree。
