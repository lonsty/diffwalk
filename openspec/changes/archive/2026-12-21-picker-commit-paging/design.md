# Design

## Context

`pickerState.loadCommits` 调用 `repo.ListCommits(branch, 80)` 并把结果缓存到 `commitCache[branch]`。没有分页概念。

## Goals / Non-Goals

**Goals:**
- 任意长度的分支历史都能通过滚动加载全部提交。
- 避免大仓库一次性拉取全部提交。

**Non-Goals:**
- 不改变提交行渲染、排序或按 hash 搜索（当前只模糊过滤分支）。

## Decisions

- `git.Repository` 增加 `ListCommitsPage(ref, skip, n)`；`ListCommits(ref,n)` 变为 `skip=0` 的包装。
- `pickerState` 增加 `commitPageSize = 80`、`commitsExhausted`、`loadingMore`、`commitFull`（分支是否已加载完）。
- `commitsLoadedMsg` 增加 `off`（该页起始偏移）与 `more`（该页是否满页）。
- 光标距末尾 20 行内、或仍在查找记忆的 `wantCommit` 时，由 `maybeMoreCommits` 异步加载下一页；`commitsLoadedMsg` 处理后通过 `nextCommitCmd` 继续追页。
- 缓存按分支累积多页；切回已有缓存时恢复已加载页并按需继续分页。切换分支/清空过滤后 `loadCommits` 重置分页状态。

## Risks / Trade-offs

- 快速移动光标可能发起多次分页请求；`loadingMore` 与 `commitGen` 防止并发重复。
