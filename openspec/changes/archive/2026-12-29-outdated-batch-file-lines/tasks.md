# Tasks

## 1. 批量文件行读取

- [x] 1.1 在 `internal/git/git.go` 增加按 rev 批量读取多路径文件行的 `FileLinesBatch`（`cat-file --batch` 单进程，路径含换行退回逐文件；缺失/失败不进入结果或 ok=false），语义与 `FileLines` 一致。验证：`go test ./internal/git` 通过。
- [x] 1.2 `internal/comment/outdated.go` 的 `ComputeOutdated` 预收集需要校验的 (rev,path) 并按 rev 批量预取，复用现有 `readLines` 缓存逻辑；结果不变。验证：`go test ./internal/comment` 通过。
- [x] 1.3 新增回归测试：多文件锚定注释 + 单侧文件缺失 + 空文件 + CRLF + 无尾换行；测量 git 进程调用数不随锚定文件数线性增长；结果与逐文件基线一致。验证：新测试通过。

## 2. 集成校验

- [x] 2.1 运行项目 CI 等价检查：`test -z "$(gofmt -l .)"`、`go vet ./...`、`go vet -tags preview ./...`、`go test -race ./...`、`go build -trimpath ./cmd/diffwalk` 全部通过。
- [x] 2.2 运行 `openspec validate outdated-batch-file-lines --strict` 通过。

## Workflow follow-up

- 按个人仓库流程在独立 worktree 中实现、跑 `/code-review`、更新归档并 squash 到 master。
