# Proposal

## Why

打开 diff 页时当前总是重新计算整份变更集的 outdated 状态：先对每个带评论的文件执行批量 blob 查询（`anchorBlobsFor`），再逐文件 `git show` 读取锚定侧内容（`ComputeOutdated`）。而在同一比较范围加载（reload）时这些结果已经算好并装载到模型上，打开文件时重算完全重复，且随带评论文件数线性增加 git 子进程。

## What Changes

- 当模型已持有与当前 `rangeKey()` 匹配、且由 reload 装载的 `anchorBlobs`/`outdatedComments` 快照时，打开 diff 直接复用快照，不再调用 `anchorBlobsFor` 与 `ComputeOutdated`。
- 快照只在真正覆盖当前全部评论时复用：store 不可用（reload 看不到内存里的 session-only 评论）或存在未持久化的 session-only 评论时退回按需计算，保证这些评论仍会被正确判定 active/outdated。
- `r`/`f` 等显式刷新路径保持重新计算 outdated 的既有语义。
- 不改变任何可见 UI 与加载/刷新语义。

## Capabilities

### New Capabilities

（无）

### Modified Capabilities

（无；本 change 通过 `terminal-ui` 的 ADDED 需求补充性能约束）

## Impact

- 代码：`internal/ui/comment.go`（`hasLoadedOutdatedSnapshot`）、`internal/ui/diff.go`（`loadCmdModeOpt` 复用判定）。
- 测试：新增 `internal/ui` 回归测试，覆盖快照复用（0 次 `git show`）、外部变更后 reload 判定、session-only 评论回退。
- 不影响 `internal/git`、`internal/store`、`internal/comment` 与 CLI。
