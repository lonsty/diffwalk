# Proposal: 减少 reload 与 quick pick 刷新中的重复 git 进程

## Why

用 `OnCommand` 计数后，一次 `New`（同步 reload）启动约 17 个 git 进程，一次 `Reload` 约 15 个，其中重复明显：

- `HeadBranchName`（`rev-parse --abbrev-ref HEAD`）在 `reloadInput()`、`performReload()` 兜底、`HeadSnapshot()` 三处各跑一次，一次 reload 至少 3 次。
- `Ref.Resolved` 对 base/head 各自先 `rev-parse --verify <rev>^{commit}` 再 `rev-parse --short <commit>`；同时 `HeadSnapshot` 已用 `git log -1 --format=%H %h` 一次拿到 HEAD 的 hash 和 short，`quickpick` 又对同一 commit 再跑 `rev-parse --short`。
- `quickpick` 的 `pinned`/`canon`/`resolveRef`/`autoBaseCached` 逐个 ref 独立 `rev-parse --verify`，`canon` 与 `Resolved` 对同一 ref 各验证/解析一次（`HEAD^{commit}` 与 `HEAD` 各跑一次）。
- `ListChanged` 之后 `DiffRange` 对 three-dot 模式还要多一次 `merge-base`，`BaselineCommit` 又调用一次 `merge-base` 与 `ResolvedCommit`。

成熟 git 工具（lazygit 等）通过一次 `rev-parse`/`for-each-ref` 批量取回分支与短哈希，避免对同一 ref 反复起进程。把一次 reload 的重复调用消除掉，能明显缩短打开仓库与刷新的等待。

## What Changes

- `HeadInfo`/`HeadSnapshot`：`git log -1 --format=%H %h` 与 `HeadBranchName` 合并为一次 `git rev-parse --abbrev-ref HEAD` 保留分支、一次 `git log -1 --format=%H %h` 取 hash/short、一次 `rev-list --count HEAD` 保留计数（不改变语义），并在 `reloadInput`/`performReload` 已拿到分支名时不再重复调用 `HeadBranchName`。
- `reloadInput()` 复用已缓存的 `m.headInfo.Branch`（若已加载），仅在缺失时调用 `HeadBranchName()`；`performReload` 使用 `in.headBranch` 不再兜底重查。
- `Ref.Resolved` 的 `rev-parse --short` 若 commit 已在 `HeadInfo` 中（HEAD）则复用 `HeadInfo.Short`。
- `quickpick` 的 `canon`/`verify`/`resolveRef` 共用同一 rev 解析缓存，避免对同一 ref 多次 `rev-parse --verify`；`Resolved` 与其共享缓存时跳过重复验证。
- `three-dot` 的 `MergeBase` 与 `BaselineCommit` 共用 `DiffRange` 的结果（在 `performReload` 中传递已解析的 range），不做重复 `merge-base`。
- 每个发现的重复调用都配 `OnCommand` 子进程计数测试断言数量下降且行为一致。

## Capabilities

### New Capabilities

（无）

### Modified Capabilities

- `git-change-list`: reload/quick pick 刷新中重复的 ref 解析与 HEAD 查询合并，git 子进程次数下降。
