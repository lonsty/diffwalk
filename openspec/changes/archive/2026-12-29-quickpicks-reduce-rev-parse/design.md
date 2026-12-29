# Design

## Context

`refreshQuickPicks` 流程：`HeadSnapshot()`（3 次 git）→ `computeQuickPicks`（每候选 `canon` 2 次 rev-parse、`Resolved` 若干）→ active 循环（每项 2 次 `canonicalRev`）。`HeadSnapshot` 已给出 HEAD 的 branch/hash/short/count。

## Goals / Non-Goals

**Goals:**

- 单次刷新内相同 ref 只解析一次，去重/active/Resolved 复用结果。

**Non-Goals:**

- 不改 quick 项的语义、标签、顺序、隐藏规则与 `Resolved` 行为。
- 不改变 `HeadSnapshot` 的 3 次 HEAD 查询约定（`TestQuickPicksRefreshQueriesHeadOnce`）。

## Decisions

- 在 `computeQuickPicks` 内建立 per-call 解析缓存 `resolvedRev map[string]string`（rev → full commit），`canon` 走该缓存；`Resolved` 的多个 `rev-parse` 若能复用同一缓存则合并：先将候选 ref 的 branch/commit 用一次 `rev-parse --verify` 解析成 full hash（批量一次命令多参数），得到 map 后构造 `git.Ref` 时填入 Short/Commit 等字段，再调 `Resolved`（其内部仍会跑少量命令，但不再重复 canonical 解析）。
- `refreshQuickPicks` 的 active 判定直接使用 `q.base`/`q.head` 已有的 Commit/解析结果与 `src`/`dst` 的解析值比较，避免对每个 q 再 `canonicalRev`。`m.base`/`m.head` 的解析可经与 compute 相同的 helper 缓存。`canonicalRev` 在 `applyFetch` 处仍需：那里是另一个入口（fetch 后对比），保留但可复用局部变量。 注意测试用 repo.OnCommand 统计；新增缓存不能增加调用数。
- 备选：全局 repo 级 rev cache —— 分支前进时易失效，不做；仅 per-refresh 局部缓存，安全。

## Risks / Trade-offs

- [缓存导致旧 commit 被复用] → 缓存生命周期仅限单次 refresh 调用，不跨调用保留。
- [测试计数断言] → 只减不增；`TestQuickPicksRefreshQueriesHeadOnce` 的 3 次 HEAD 查询保持不变。

## Open Questions

（无）
