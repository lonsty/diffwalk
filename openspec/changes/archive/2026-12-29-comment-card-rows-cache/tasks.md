# Tasks

## 1. 评论卡片换行缓存

- [x] 1.1 设计/实现 `commentCardBodyRows` 的按 (评论内容指纹, inner 宽度) 缓存：在 `comment_card.go` 增加缓存读取/写入 helper，`commentCardRows` 与 `renderCommentCardRow` 共用；model 增加共享缓存字段并在 `New`/`NewRepoPicker` 初始化、`applyReloadResult` 等重载点清理。验证：`go test ./internal/ui -run 'Test.*Comment|Test.*Card'` 通过。
- [x] 1.2 新增回归测试：同一线程多行渲染结果与无缓存一致；回复/编辑/解决后立即反映新内容；宽度变化重算；`renderCommentCardRow` 在无缓存模型（直接构造 diffDisplay）时仍正确。验证：新测试通过。

## 2. 集成校验

- [x] 2.1 运行项目 CI 等价检查：`test -z "$(gofmt -l .)"`、`go vet ./...`、`go vet -tags preview ./...`、`go test -race ./...`、`go build -trimpath ./cmd/diffwalk` 全部通过。
- [x] 2.2 运行 `openspec validate comment-card-rows-cache --strict` 通过。

## Workflow follow-up

- 按个人仓库流程在独立 worktree 中实现、跑 `/code-review`、更新归档并 squash 到 master。
