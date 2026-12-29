# Proposal: fetch 完成后比较 ref 复用已解析结果

## Why

`applyFetch`（`internal/ui/model.go`）在 fetch 成功前后用 `m.canonicalRev(m.base.Rev())` / `m.canonicalRev(m.head.Rev())` 对比 ref 是否移动：每次调用都执行一次 `git rev-parse --verify`，fetch 后共 4 次（before base/head + after base/head），再加上 `refreshQuickPicks` 内部对同一批 rev 的 `rev-parse`。实际上 fetch 前后的解析结果可以由一次批量 `git rev-parse` 或复用 `refreshQuickPicks` 的共享 rev 缓存来获得，减少子进程与重复解析。成熟工具在 fetch/pull 后比较 `rev-parse` 结果的常用做法是同一次批量解析或复用已有解析缓存。

## What Changes

- `applyFetch` 改为在 fetch 成功后调用一次共享解析（如利用 `refreshQuickPicks` 产出的 `revCache`），或在 fetch 前预取一次 base/head 解析、fetch 后复用同一批量解析函数；避免对同一 rev 重复 `rev-parse`。
- 行为保持：若 base 或 head 解析值变化则触发 reload；否则给出 up to date 提示；错误路径不变。

## Capabilities

### New Capabilities

（无）

### Modified Capabilities

- `terminal-ui`: fetch 后 ref 变化判断复用解析结果，减少重复 `rev-parse` 子进程且判定结果不变。
