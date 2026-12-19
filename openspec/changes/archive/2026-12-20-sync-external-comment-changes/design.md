# Design

## Context

`internal/ui/comment.go` 的 `rereadComments` 当前把内存中所有不在数据库返回集合里的评论都合并回 `fresh`。它无法区分「数据库之外的会话评论」和「已在数据库中加载、随后被外部删除的评论」，导致删除被复活。`commentState` 目前只存 `comments`、`outdatedComments`、`foldedComments`、`actor` 等，没有记录哪些评论是本次会话持久化过的。

`comment_outdated.go` 的 `reattachID` 指向当前处理的 outdated 评论；`rereadComments` 在删除/解决/挂载/重读前被调用，但调用后不校验 `reattachID` 是否仍有效。

## Goals / Non-Goals

**Goals:**
- 外部删除的评论在重读后不复活；只保存从未持久化的会话评论。
- outdated 循环在重读导致当前评论失效时自动前进或退出。
- 外部新增评论在重载后按现有 `ComputeOutdated` 判定状态。

**Non-Goals:**
- 不更改评论存储 schema、CLI 语义、作用域键公式。
- 不引入后台轮询；TUI 仍在 `r`、打开文件、写操作前和重载时重读。

## Decisions

### 1. 用已持久化集合区分会话评论

在 `commentState` 增加 `loadedIDs map[string]bool`（评论 ID → 是否来自数据库/已成功持久化）。`rereadComments` 以数据库结果为准重建 `m.comments`；仅对 `loadedIDs[id] == false` 的旧内存评论做保留。重读后 `loadedIDs` 只包含数据库返回的 ID；之后新建/回复/编辑成功的评论把其 ID 加入集合；无 store 或 store 不可用时新建评论保持不在集合中，重读（若 store 可用时）保留。

在 `applyReloadResult` 中，从 `res.comments` 重建 `loadedIDs`；store 不可用时保留旧会话评论并维持其非持久化标记。`applyCreate` / `applyEditRoot` / `addReply` 成功写入后把 ID 标为已加载。纯内存兜底写入不标。

备选：比较 `updated_at` 判断删除——无法发现删除；直接丢弃内存全部评论——破坏 store 不可用时的会话评论。选集合方案。

### 2. outdated 模式重读后修复当前条目

新增 `m.revalidateOutdated()`：在 `rereadComments` 之后调用（或在 `updateReattachKey`/`handleReattachMouse` 的重读路径后），若 `m.reattachID != ""` 且该 ID 不再存在于当前文件 outdated 列表中（被删除或不再 outdated），按 `startReattach` 同样的优先级选下一条剩余条目（未解决优先、创建顺序），没有剩余则清空 `reattachID` 退出模式并清除 pre-attach。若条目仍有效则只清理不再符合的 pre-attach。

### 3. 外部新增评论的状态

`diffReload` 与 `openDiff` 调用 `rereadComments` 后已有 `loadCmd` 的 `ComputeOutdated` 路径重新判定；补一处：`rereadComments` 本身不重算 outdated（避免写路径额外 git 调用），但 diff 重载（用户按 `r`）触发 `ComputeOutdated`。新增测试覆盖外部新增并重载后状态正确。

## Risks / Trade-offs

- [会话评论集合需要所有写入口同步维护，遗漏会让外部删除复活或误删会话评论] → 写入口集中在 `applyCreate`/`applyEditRoot`/`applyDelete`/`addReply` 与重载合并处，加回归测试覆盖 CLI 删除 + TUI 重读。
- [outdated 重校验在每次按键前调用是否有额外开销] → 只做 map 查找，无 git 调用，开销可忽略。
