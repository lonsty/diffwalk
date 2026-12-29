# Tasks

## 1. 复用 HEAD 快照与分支名

- [x] 1.1 `git.HeadSnapshot` 增加可复用分支名的入口或允许跳过分支查询；`reloadResult` 携带 `headBranch`，`applyReloadResult` 刷新 quick picks 时传入避免重复 `rev-parse --abbrev-ref HEAD`。
- [x] 1.2 `reloadInput` 记录 `headBranchKnown`，`performReload` 仅在未知时兜底查询；`reloadInput()` 在 HEAD 快照可用时复用其分支名。

## 2. 复用 rev 与短哈希解析

- [x] 2.1 `computeQuickPicksCached` 中 `resolveRef` 复用 `HeadInfo.Short`（HEAD commit），`canon`/`verify`/`resolveRef` 共享同一 rev 解析缓存，消除对同一 ref 的重复 `rev-parse --verify`。
- [x] 2.2 确认 `quickpick` 活跃项、MR 身份、`rangeKey` 与旧实现一致。

## 3. three-dot merge-base 复用

- [x] 3.1 为 `git.Repository` 增加接收已解析比较范围的变更列表入口，`performReload` 在 three-dot 下先求一次 merge-base 并传给变更列表与基线提交。

## 4. 回归测试与校验

- [x] 4.1 新增 `internal/ui/reload_git_calls_test.go`（用 `OnCommand` 计数）断言：一次 reload 中 `rev-parse --abbrev-ref HEAD` 最多一次、无重复 rev-parse 同一 ref、three-dot 只有一次 `merge-base`；并对比旧行为结果一致。
- [x] 4.2 运行项目 CI 等价检查：`test -z "$(gofmt -l .)"`、`go vet ./...`、`go vet -tags preview ./...`、`go test -race ./...`、`go build -trimpath ./cmd/diffwalk` 全部通过。
- [x] 4.3 运行 `openspec validate reload-git-call-budget --strict` 通过。

## Workflow follow-up

- 按个人仓库流程在独立 worktree 中实现、跑 `/code-review`、更新归档并 squash 到 master。
