# Tasks

## 1. 评论锚点索引

- [x] 1.1 在 `internal/ui/model.go` 的 `commentState` 增加 `anchorIndex`/`anchorIndexPath`；在 `internal/ui/comment.go` 实现 `buildAnchorIndex`、`invalidateAnchorIndex`，并将 `commentFor` 改为优先查索引、无索引回退线性扫描。验证：`go test ./internal/ui -run 'Test.*Comment'` 通过。
- [x] 1.2 在 `internal/ui/diff.go` 的 `rebuildDiffDisplay` 开头构建当前文件索引；在 `rereadComments`、`applyDelete`、`applyEditRoot`、`applyCreate`、`addReply`、`deleteCommentByID`、`applyAnchorUpdate`、`applyReloadResult` 中调用 `invalidateAnchorIndex`。验证：`go test ./internal/ui -run 'Test.*Comment|Test.*DiffDisplay'` 通过。
- [x] 1.3 新增回归测试：索引查找与线性扫描在所有锚点形态下结果一致且跳过 outdated；评论新增、删除、解决/重新打开、重新挂载、reload 后索引立即同步。验证：新测试通过。

## 2. 集成校验

- [x] 2.1 运行项目 CI 等价检查：`test -z "$(gofmt -l .)"`、`go vet ./...`、`go vet -tags preview ./...`、`go test -race ./...`、`go build -trimpath ./cmd/diffwalk` 全部通过。
- [x] 2.2 运行 `openspec validate comment-anchor-index --strict` 通过，并确认 spec 场景在测试中均有覆盖。

## Workflow follow-up

- 按个人仓库流程在独立 worktree 中实现、跑 `/code-review`、更新归档并 squash 到 master。
