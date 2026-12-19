# Design

## Context

上一变更 `sync-external-comment-changes` 增加了 `revalidateOutdated()` 并在 `updateReattachKey`/`handleReattachMouse` 入口调用。`confirmReattachTarget`（Enter/双击/点击）与 `toggleResolveCommentByID`/`deleteCommentByID` 在重读后没有做同样的校验。

## Goals / Non-Goals

**Goals:**
- 所有 outdated 模式的写路径在重读后对失效的当前条目保持一致：自动前进或退出，清空 pre-attach。

**Non-Goals:**
- 不改动正常（条目有效）路径的行为与文案。

## Decisions

- 在 `confirmReattachTarget` 的 `rereadComments` 之后调用 `revalidateOutdated()`，若 `reattachID` 发生变化（原 ID 已失效）则直接返回（已由 `revalidateOutdated` 重建显示并清理 pre-attach）。
- `updateReattachKey` 的 `x` 与 `d` 分支在 `toggleResolveCommentByID`/`deleteCommentByID` 返回未找到时，先 `revalidateOutdated`，模式仍有条目则保持提示语义不变。
- `revalidateOutdated` 已经包含 `clearPreAttach()` 与 `ensureDiffDisplayCurrent()`，无需新增状态字段。

## Risks / Trade-offs

- [双重重读] → 少量数据库读取（无 git 调用），可接受。
