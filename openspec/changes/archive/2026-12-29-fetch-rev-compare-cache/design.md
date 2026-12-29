# Design

## Context

`applyFetch` 中 `m.canonicalRev(rev)` 执行 `repo.Out("rev-parse", "--verify", rev)`，未找到返回原串。调用 4 次。`refreshQuickPicks` 内部已有 per-call `revCache map[string]string`（`quickpick.go:264-282`），解析 base/head/quick pick 的 rev。两者在同一流程先后执行，但缓存互不共享。

## Goals / Non-Goals

**Goals:**

- fetch 前后对 base/head 的解析各只做一次（或批量一次），且与 `refreshQuickPicks` 共享解析结果。
- 行为与原实现完全一致（解析失败返回原串）。

**Non-Goals:**

- 不改 fetch 命令、reload 流程、quick pick 计算逻辑。

## Decisions

- 新增 `git.Ref.CanonicalRevs`? 更简单：在 `git.Repository` 增加批量 `RevParseAll(revs []string) map[string]string`，用单次 `git rev-parse --verify` 不支持多参数（会输出多条，遇错非零退出），可用 `git rev-parse --verify rev1 rev2...` 在全部存在时输出每行一个，否则失败。稳妥方案：在 `applyFetch` 内建立 `resolver := map[string]string{}` 并复用 `canonicalRev` 的缓存化版本。
  - 但 `refreshQuickPicks` 每次新建自己的 `revCache`。把它提升为 `m.refreshQuickPicksCached(cache)`？会更改函数签名者多。更简单：`applyFetch` 先调用 `m.refreshQuickPicksWithCache(cache)`（新增内部函数接受 `map[string]string`，`refreshQuickPicks` 调用它传新 map），拿到 cache 后 `canonicalRevCached(cache, rev)` 复用。fetch 前后：before 用 cache 解析（fetch 前），fetch 后需要重新解析——因为 refs 可能变了，不能复用 fetch 前的值！所以只能：fetch 前解析 before；fetch 后重新 `refreshQuickPicksWithCache`（新 cache）再解析 after 复用同一 cache 内结果。这样 fetch 前 base/head 各 1 次 rev-parse，fetch 后 base/head 复用 refreshQuickPicks 的 cache（若该 rev 在 quick picks 计算中已解析），显著减少重复。
  - 现状 fetch 前 2 次 + refreshQuickPicks 若干（含 base/head）+ fetch 后 2 次（重复 refreshQuickPicks 已解析的）。优化后 fetch 后 2 次可复用。
- 具体：把 `refreshQuickPicks` 的 `revCache` 与 `rev` 逻辑抽到 `refreshQuickPicksWithCache()` 返回 cache 或方法 `revResolver()`。让 `applyFetch` 在调用 refresh 后使用该 cache 做 after 解析。

## Risks / Trade-offs

- [缓存语义] → 只用于 fetch 成功后同一时点的 after 比较，不影响 fetch 前 before 值。
- [refreshQuickPicks 其他调用] → 保持无参版本行为不变。
