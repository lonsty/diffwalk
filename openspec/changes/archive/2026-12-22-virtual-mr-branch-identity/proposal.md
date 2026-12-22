# Proposal

## Why

评论应挂在“虚拟 MR”上：只要比较两端仍是同一对分支，分支如何前进（提交、fetch、rebase）都不应改变评论所属的 scope。当前实现仅在 base 是纯分支引用（未带固定 commit）且 head 是分支或 working tree 时才生成 MR 键；一旦用户从 picker 选择历史 commit 把 base 固定为 `origin/master@5b914ab`，或 head 是 working tree 且在分支 tip 选择之间切换，scope 就退化为 commit 对/`wt@<HEAD>` 的 range key，提交后评论立即“消失”，即使 UI 上看起来仍是同一对分支。

## What Changes

- 重写审阅身份解析：只要 base 端带有分支名（`Branch` 非空，`Commit` 是否固定不再影响身份），且 head 端是分支引用（无论是否固定 commit）或检出分支上的 working tree，就生成稳定的 MR 键 `<modePrefix><baseBranch>...<featureBranch>`；base/head 的 `Commit`、`Behind`、`AtTip` 仅用于 diff 内容与 chip 展示，不参与身份。
- head 为 detached HEAD 的 working tree、或 base 端无法确定分支名时，才使用 range 键；range 键继续按解析后 commit 计算（working tree 为 `wt@<HEAD>`）。
- 统一 `headBranch` 的来源（`rangeKey`、`performReload`、`applyCreate`、`persist` 使用同一规则），避免 `m.headInfo.Branch` 为空时回退不一致。
- 更新 TUI/CLI 测试与规格，明确“固定 base commit 仍属于该分支的 MR”，并补充 head 分支提交、base 分支前进后 scope 保持不变的回归测试；一次性修复本地 SQLite 中因旧规则挂到 range scope 的 3 条评论，不改动应用代码做兼容迁移。

## Capabilities

### New Capabilities

无。

### Modified Capabilities

- `review-comments`: 收紧“审阅（MR）身份”的判定条件，分支端带固定 commit 仍归入 MR；只有 detached HEAD working tree 等真正非分支比较才使用 range 键。
- `review-state`: 与 `review-comments` 一致，说明 MR 身份不依赖解析后的 commit；range 键仅用于无分支身份的比较。
- `comment-cli`: 说明 CLI `--base`/`--head` 的固定 commit 解析沿用相同 MR 身份规则。

## Impact

- `internal/store/store.go`: `ReviewIdentity`、`ResolvedHeadKey` 的身份键生成逻辑与注释。
- `internal/ui/model.go`: `rangeKey`、`persist`、`applyCreate` 的 head 分支来源与 kind 判定。
- `internal/ui/store_test.go`、`internal/ui/mr_identity_test.go`、`cmd/diffwalk/comment_test.go`、`internal/store/store_test.go`: 更新并新增身份稳定性回归测试。
- `openspec/specs/review-comments/spec.md`、`openspec/specs/review-state/spec.md`、`openspec/specs/comment-cli/spec.md`、`README.md`: 更新 MR 身份语义说明。
- 本地 `~/.diffwalk/diffwalk.db`（一次性人工修复 3 条测试评论的 scope，不写入兼容代码）。
