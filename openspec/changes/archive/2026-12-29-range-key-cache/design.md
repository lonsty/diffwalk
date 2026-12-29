# Design

## Context

`rangeKey()`（`internal/ui/model.go`）在 `m.repo == nil` 时返回 `m.rangeScope`，否则调用 `reviewIdentity(m.repo, m.compare, m.base, m.head, m.headBranchName())`。MR 分支对 key 不解析 commit；range 分支调用 `ResolvedCommit`，对 branch ref 会执行 `rev-parse --verify`。

调用点：`diff.go:117`（loadCmdModeOpt 计算 scope）、`comment.go:201`（rereadComments）、`comment.go:342`（CreateComment）、`model.go:1034`（diffLoadedMsg stale 检查）、`model.go:1484`（persist SaveMarks）、`layout.go:753`（displayScope 悬停 chip）。

## Goals / Non-Goals

**Goals:**

- 相同比较输入重复调用 `rangeKey` 不再触发 git rev-parse，O(1) 复用。
- 输入变化（base/head/compare/headBranch/repo）自动失效重算；值语义复制模型安全。

**Non-Goals:**

- 不改 `reviewIdentity`/`ResolvedCommit` 语义，不改 MR 判定规则。
- 不缓存 `reviewIdentity` 之外的 git 调用（如 `rangeScope` 写入时机不变）。

## Decisions

- 在 `changeListState`（或 model 的嵌入状态）增加值字段缓存：
  ```go
  rangeKeyCache      string
  rangeKeyCacheValid bool
  ```
  以及上次计算的输入键：repo 指针、compare、base git.Ref、head git.Ref、headBranch string（直接比较输入结构体，或把输入键存入缓存结构）。因为 model 按值复制（Bubble Tea），值字段随模型复制，共享安全；用 `rangeKeyInputs` 比较所有输入一致才复用。
- 方案备选：在 `rangeScope` 已加载后直接返回它作为 rangeKey —— 但 stale 检查依赖实时值区分“加载后用户又切换了 ref/模式”，直接返回 rangeScope 会破坏 `diffLoadedMsg` 对过时加载的检测。因此缓存必须键控于当前输入并在输入变化时重算。
- headBranchName() 读取 headInfo.Branch（不触发 git），作为输入之一。

## Risks / Trade-offs

- [值字段缓存随 model 复制] → 输入比较保证复制后输入不同的模型不会错误命中；命中条件严格比较全部输入。
- [内存] → 固定小字段。
