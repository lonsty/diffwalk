# Tasks

## 1. 实现

- [x] 1.1 `internal/store/store.go`：`PathFingerprints`；`internal/ui/store.go` 改调用。
- [x] 1.2 `cmd/diffwalk/mark.go`：`runMarkCLI`、list/add/remove/clear、范围与文件列表/指纹/标记读写。
- [x] 1.3 `cmd/diffwalk/main.go` 分派与 usage；README `## Mark CLI`。

## 2. 测试与校验

- [x] 2.1 `cmd/diffwalk/mark_test.go` 覆盖 list 过滤/JSON/指纹失效、add/remove/clear、dry-run、路径校验与范围错误。
- [x] 2.2 CI 等价检查 + `openspec validate mark-cli --strict`。

## Workflow follow-up

- worktree → `/code-review` medium → 修正 → spec 同步/归档 → squash push → 清理。
