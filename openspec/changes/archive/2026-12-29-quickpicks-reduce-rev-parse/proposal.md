# Proposal

## Why

每次 `refreshQuickPicks()`（每次 reload/applyFetch 调用）都对 base/head 和每个 quick pick 反复执行 `rev-parse --verify`：`computeQuickPicks` 的 `canon` 对两套 ref 各跑一次、`Resolved()` 又各跑 2~4 次，随后 `refreshQuickPicks` 的 active 判定再对每项各跑一次 `canonicalRev`；单次刷新可启动 10 个以上 git 子进程。`refreshQuickPicks` 已有 `HeadSnapshot` 一次性拿到的 HEAD hash/branch，这些 rev 多数已经解析过，属于重复询问 git。

## What Changes

- `computeQuickPicks` 内部解析出每个候选 ref 的完整 commit 后，复用该结果做去重与 active 比对，不再对同一 ref 重复 `rev-parse`；`refreshQuickPicks` 用每个 quickPick 已解析的 commit（或一次批量 `rev-parse`）判定 active，而非逐项 `canonicalRev`。
- 行为与结果不变（quick 项集合、顺序、标签、active 标记、`Resolved` 的 Short/Behind/AtTip 语义保持不变），仅减少冗余 git 进程。

## Capabilities

### New Capabilities

（无）

### Modified Capabilities

（无；本 change 通过 `ref-quick-picks` 的 ADDED 需求补充 git 调用约束）

## Impact

- 代码：`internal/ui/quickpick.go`（`computeQuickPicks`、`refreshQuickPicks`、`canonicalRev` 使用点）。
- 测试：新增回归测试统计 refreshQuickPicks 的 `rev-parse` 次数上限（并保持结果与现有断言一致），现有 `TestQuickPicksRefreshQueriesHeadOnce` 保持通过。
- 不影响其他模块与 CLI。
