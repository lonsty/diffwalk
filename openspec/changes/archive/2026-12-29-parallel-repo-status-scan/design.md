# Design

## Context

`scanRepos(root, gen)` 先 `git.DiscoverReposErr(root)`，再对每个 `RepoInfo` 串行调用 `git.StatusSummary(info.Path)`，最后返回 `reposScannedMsg{gen, entries}`。

## Goals / Non-Goals

**Goals:**

- 并发执行每仓库状态读取，保持结果顺序与错误语义不变。
- 限制并发度，避免仓库数大时产生过多并发子进程。

**Non-Goals:**

- 不改发现逻辑、仓库树展示、过滤或选择页交互。
- 不改 `git.StatusSummary` 的解析语义。

## Decisions

- 在 `scanRepos` 中先分配 `entries := make([]repoEntry, len(infos))`，用信号量通道（容量 8，按 GOMAXPROCS 或固定上限的较大/较小值，固定 8 简单可预测）控制并发，`sync.WaitGroup` 等待全部完成后返回。每个 goroutine 只写自己下标的 `entries[i]`，无数据竞争。
- 备选：使用 `errgroup.SetLimit` —— 项目未依赖 x/sync，使用标准库 sync 足够。
- 失败语义：`git.StatusSummary` 本身把失败转为 `RepoStatus{Err: true}`，goroutine 无需额外错误通道。

## Risks / Trade-offs

- [并发子进程资源占用] → 固定上限 8 个并发 git 进程，内存/IO 可控。
- [结果顺序] → 预分配切片按索引写入，顺序天然与 infos 一致。
