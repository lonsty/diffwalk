# Design

## Context

一次 `New`/`Reload` 的 git 调用序列可观测（测试用 `OnCommand`）。当前重复点：

1. `HeadBranchName()`（`rev-parse --abbrev-ref HEAD`）：`reloadInput()` 一次，`performReload()` 当 `in.headBranch == ""` 兜底一次，`refreshQuickPicksWithCache()` 经 `HeadSnapshot()` 再一次。
2. `Ref.Resolved` 对每个带 commit 的 ref 做 `rev-parse --verify <rev>^{commit}` 与 `rev-parse --short`；`HeadSnapshot` 已提供 HEAD 的 `Hash`/`Short`，`quickpick.resolveRef` 仍对同一 commit 调 `rev-parse --short`。
3. `computeQuickPicksCached` 的 `canon`（`rev-parse --verify`）与 `resolveRef`/`verify` 对同一 ref 各解析一次，且 `HEAD~N`/`branch^{commit}` 形式不同导致同一对象多次验证。
4. three-dot 模式：`ListChanged` → `DiffRange` 调 `MergeBase(base, head)`，`performReload` 的 `BaselineCommit` 再调一次 `MergeBase` 并 `ResolvedCommit` 再验证同一个 base。

## Goals / Non-Goals

**Goals:**

- 消除同一 reload 内对同一 ref/HEAD 的重复 git 进程；子进程数可测下降且结果一致。
- 保持所有解析失败的兜底与语义不变（detached、无提交、不存在的 ref）。

**Non-Goals:**

- 不引入跨 reload 的长期缓存（避免过期状态），不改 git 命令输出解析语义，不修改公开 API 行为。

## Decisions

- **HEAD 分支复用**：`reloadInput()` 在 `m.headInfo.Branch != ""` 或已有快照时优先用 `m.headInfo.Branch`，仅当 `m.headInfo.Hash == ""`（尚未读过 HEAD 快照）且需要时调用 `m.repo.HeadBranchName()`；但 `HeadSnapshot` 在 `applyReloadResult` 的 `refreshQuickPicks` 才刷新，因此让 `performReload` 使用 `in.headBranch`（`reloadInput` 填一次），并删除 `performReload` 内的兜底重查（空字符串本来就是合法 detached 结果；只有调用方完全没填时才在 `reloadInput` 里查）。注意 `reloadInput()` 的语义：`m.headInfo.Branch` 可能尚未初始化（New 首次 reload），此时 `m.repo.HeadBranchName()` 一次；`refreshQuickPicks` 的 `HeadSnapshot` 内 `HeadBranchName` 再调一次——把 `HeadSnapshot` 改为接受可选已有 branch，或在 `HeadSnapshot` 中合并调用：`HeadSnapshot` 保持一个 `git rev-parse --abbrev-ref HEAD` + `git log -1 --format=%H %h` + `rev-list --count HEAD`；将 `applyReloadResult` 前把 `in.headBranch` 写入一个可传入 `HeadSnapshot` 的字段不可行（模型拷贝），因此首选 `refreshQuickPicksWithCache` 接受一个可选的已知 branch（来自 `reloadInput`）或先让 `HeadSnapshot` 变体 `HeadSnapshotWithBranch(branch string)`，当 branch 非空跳过 `rev-parse --abbrev-ref HEAD`。`applyReloadResult` 目前不带 `headBranch`；`res.head...` 保存 `headBranch` 在 `reloadResult` 中（新增字段，内部结构）。
- **短哈希复用**：`quickpick.resolveRef` 中若 `r.Commit == head.Hash` 且 `r.Short == ""` 用 `head.Short`；`Ref.Resolved` 无法拿到 HeadInfo，不改其签名，改为在 `refreshQuickPicksWithCache`/`computeQuickPicksCached` 的 `resolveRef` 里查 `headInfo`。`HeadSnapshot` 的 `git log -1 --format=%H %h` 输出直接填 `Hash`/`Short`。
- **rev 解析缓存共享**：`computeQuickPicksCached` 已经用 `resolved map[string]string`，但 `canon` 用 `rev-parse --verify <rev>`、`resolveRef` 用 `rev-parse --short`/`rev-parse --verify <branch>`；把 `canon` 与 `autoBaseCached.verify` 合并为一个 `verify(rev)`（缓存 key 为原始 rev），`resolveRef` 的 `Short` 解析先查缓存里已解析的 `<rev>^{commit}` 是否能匹配；`HEAD~N` 的 `rev-parse --verify` 已在 `resolved` 缓存里。重点消除同一 `rev` 的 `canon` + `verify` 双查（`autoBaseCached` 的 base 分支、`quick.base.Rev()`）。
- **three-dot merge-base 复用**：`performReload` 需要 `ListChanged` 的 `DiffRange` 与 `BaselineCommit` 的 `MergeBase`。`ListChanged` 内部调用 `DiffRange` 不可外泄，但 `BaselineCommit(repo, mode, base, head)` 对 three-dot 再调 `MergeBase(from, head)`。在 `performReload` 中，当 `mode == ThreeDot` 时先用一次 `repo.MergeBase(base.Rev(), head.Rev())` 得到 `mb`，然后传一个已解析的 range 给 `ListChanged`（新增 `ListChangedRange(rng []string, headWT bool, exclude)` 或 `ListChangedWithRange`）；`BaselineCommit` 使用同一 `mb`（新增 `BaselineCommitFrom(base, mb)` 或在 ui 侧直接用 mb）。保持 `ListChanged` 原签名对测试兼容。

## Risks / Trade-offs

- [语义细节] `performReload` 去兜底后，若外部测试直接调用 `performReload` 且没填 `headBranch`，detached/MR 判定会变；在 `performReload` 保留“仅当 `in.headBranch == ""` 且 `in.repo != nil` 时”无法区分“已查为空”与“未填”。解决：`reloadInput` 加 `headBranchKnown bool`，`performReload` 只在未知时兜底。保持测试构造的 `reloadInput` 兼容。
- [merge-base 失败] three-dot 下 `MergeBase` 失败时 `DiffRange` 报错，`BaselineCommit` 原本会再尝试一次 `MergeBase` 后回退 `ResolvedCommit`；复用 mb 时若失败，与 `ListChanged` 的错误路径一致（reload 已失败返回），不改变成功路径结果。
- [快速路径等价] 所有删除的调用都要有 `OnCommand` 计数测试断言减少、且对应输出/行为测试（quickpick 活跃项、MR 身份、rangeKey）不回归。
