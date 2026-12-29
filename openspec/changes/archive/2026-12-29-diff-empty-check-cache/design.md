# Design

## Context

`viewDiff`（`internal/ui/diff.go`）在非 loading 非 error 时遍历 `m.diffLines` 做 `strings.TrimSpace(stripANSI(ln)) != "" && t != "(no changes)"` 判定空内容。`applyDiffLoaded` 已计算 `m.diffPlain = plainTexts(text)`（逐行 stripANSI），后续渲染只需 TrimSpace 判定。

## Goals / Non-Goals

**Goals:**

- 每帧空内容判定不再对差异行调用 stripANSI；复用 `m.diffPlain`。
- 输出与旧逻辑完全一致（包括测试直接设置 `m.diffLines` 而未设置 `diffPlain` 的场景）。

**Non-Goals:**

- 不改空态文案/布局、不改 diff 加载/重载流程。

## Decisions

- 新增辅助函数 `diffLinesEmpty(plain []string) bool`（或在 viewDiff 内直接循环）：遍历 `m.diffPlain` 用 `strings.TrimSpace(pl)` 判定。
- 当 `len(m.diffPlain) == 0 && len(m.diffLines) > 0`（直接构造模型/测试未走 applyDiffLoaded）时回退到旧的 `stripANSI` 循环，保证行为一致。
- 备选：在 `applyDiffLoaded` 预存 `diffEmpty bool` 字段 —— 需要处理所有重置点并可能与其他路径不同步；复用已存在的 diffPlain 更局部。

## Risks / Trade-offs

- [diffPlain 与 diffLines 不同步] → 两者仅在 applyDiffLoaded / closeDiff / openDiff / 错误路径同时赋值/清空；回退分支覆盖不一致场景。
