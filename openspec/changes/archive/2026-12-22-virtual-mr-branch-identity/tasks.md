# Tasks

## 1. 身份解析与调用点

- [x] 1.1 重写 `internal/store/store.go` 的 `ReviewIdentity`：base 带分支名即视为分支端，head 为分支引用（含固定 commit）或检出分支 working tree 时返回 `<modePrefix><baseBranch>...<featureBranch>`；保留 `ResolvedHeadKey` 原语义，range 键仅在无分支对时按解析后 commit / `wt@<HEAD>` 生成。同步注释。
- [x] 1.2 在 `internal/ui/model.go` 新增统一 `headBranchName()` 辅助并让 `rangeKey`、`persist`、`applyCreate` 与 `performReload` 使用一致来源；确认 `comment.go` 的 MR/range kind 判定与键一致。
- [x] 1.3 检查 `cmd/diffwalk/comment.go` 的 `resolveRefArg` 与 `deriveScope`：分支名参数（双方都是分支引用）自动生成 MR，纯 commit hash 参数该端无分支名仍走 range；保持与 TUI picker 固定 commit 携带 `Branch` 的语义一致，无兼容逻辑。

## 2. 测试与文档

- [x] 2.1 更新 `internal/store/store_test.go`、`internal/ui/store_test.go` 的身份测试：固定 base commit + 分支/working tree head 仍为 MR 键，detached working tree 才走 `wt@` range 键；新增固定 base/head 与分支 tip 互通的断言，以及同一分支 `HEAD~n..HEAD` 保持独立 range 键的断言。
- [x] 2.2 在 `internal/ui/mr_identity_test.go` 增加回归测试：固定 base `master@历史 commit` + 分支/working tree 创建评论后，在 head 分支提交、base 分支前进并重载，scope 键保持 `master...feature/x`，评论仍被加载且按 blob 判定 active/outdated；切换 head 分支仍隔离。
- [x] 2.3 更新 `cmd/diffwalk/comment_test.go`：`--base <commit hash>` 仍按 commit-only range 键，分支名参数推导 `master...feature/x` MR 键，并覆盖 detached HEAD 的 `base..wt@<HEAD>` range 键。
- [x] 2.4 更新 `README.md` 的 MR 身份说明与主 specs 同步（归档 change 时 sync）。

## 3. 验证与交付

- [x] 3.1 运行 `gofmt -l .`、`go vet ./...`、`go vet -tags preview ./...`、`go test -race ./...`、`go build`（含 preview）全部通过。
- [x] 3.2 运行 `/code-review high` 检查全部改动并修复真实问题、补回归测试后重跑 CI。
- [x] 3.3 一次性备份并修复 `~/.diffwalk/diffwalk.db` 中 3 条测试评论的 scope 到 `origin/master...yazi-all-files`（含目标 scope 行）。
- [x] 3.4 归档 `virtual-mr-branch-identity`（同步 specs），squash commit 并推送 master，清理 worktree/分支，重建二进制，demo verify。
