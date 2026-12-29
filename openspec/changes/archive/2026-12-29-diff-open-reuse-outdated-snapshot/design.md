# Design

## Context

见 `proposal.md` 的 Why。当前 `loadCmdModeOpt` 在 `computeOutdated=true` 时对已带评论的文件调用 `anchorBlobsFor`（2 次 `Fingerprints`，即 2 个 git 进程）并调用 `comment.ComputeOutdated`，后者对每个被评论文件按锚定侧调用 `repo.FileLines`（每个一次 `git show`）。而 `reload` 管道的 `fingerprintsAndBlobs` + `ComputeOutdated` 已经用同一组输入算好 `m.anchorBlobs` 与 `m.outdatedComments` 并装入模型（`m.rangeScope` 记录装载范围）；`reloadMsg` 处理分支对当前 diff 的刷新已传 `computeOutdated=false`，说明「刚 reload 完就不重算」是既有约定。`openDiff` 走 `loadCmdMode(path, true)`，仍然重算。

## Goals / Non-Goals

**Goals:**

- 打开 diff 时在同一范围复用 reload 快照，去掉重复的 `ComputeOutdated`/`anchorBlobsFor` 与 `git show`。
- 保证快照缺失或未覆盖当前评论（store 不可用、session-only 评论）时退回原有按需计算。

**Non-Goals:**

- 不改 `r`/`f` 显式刷新路径的重算语义。
- 不改 `internal/git`/`internal/store`/`internal/comment` 的接口与 CLI。
- 不调整可见 UI、键位与加载/刷新语义。

## Decisions

- 决定：在 `comment.go` 增加模型方法 `hasLoadedOutdatedSnapshot(scope)`，条件为：`scope != ""`、`m.rangeScope == scope`、`m.anchorBlobs.Head != nil`、`m.outdatedComments != nil`，且 `m.store == nil || m.store.Available()`，且 `m.comments` 中所有评论 id 都在 `m.loadedIDs` 中（无 session-only 评论）。`loadCmdModeOpt` 在模型上同步求值 `reuseOutdated := computeOutdated && opened && m.hasLoadedOutdatedSnapshot(scope)`，异步 cmd 内只在 `!reuseOutdated` 时执行原 fallback 计算，复用时不返回 `outdated`（nil），因此 `applyOutdated` 跳过、保留 reload 快照。
- 只对 `opened` 路径复用：`r`/`f` 刷新必须重新判定评论状态，保持原行为。
- 备选：在 `rangeScope` 变化时清空快照 → 无法区分「快照缺失」与「快照为空」，且仍需处理 session-only 评论；按条件判断更直接。

## Risks / Trade-offs

- [快照复用导致 outdated 过时] → 复用限定 `scope == m.rangeKey()`、`rangeScope` 已装载且评论全部来自 store；范围变化走 reload 重建快照。
- [store 不可用或 session-only 评论回归] → `hasLoadedOutdatedSnapshot` 显式拒绝这两种情况，并有回归测试覆盖。
- [测试计数断言] → 只减少 git 调用，不增加；新增测试断言打开时 `show` 次数为 0。

## Open Questions

（无）
