# Design

## Context

picker 原来调用 `ListCommits(branch, 80)` 一次性取 80 条。需要按可视高度分页并让键盘/滚轮/窗口变化都能继续加载，同时不重复加载、不丢缓存、不因过期结果污染缓存。

## Decisions

- 页长：`commitPageSize()` 返回 `pickerViewport().listRows()`（`bodyHeight()-1`，扣除列头）。
- 缓存：`commitCache map[branch]*commitCacheEntry{items, exhausted}`；`exhausted` 在收到少于请求数的页时置位。
- 一致性：每个请求带 `commitGen` 与 `skip`；`applyCommits` 在写入缓存前校验 gen、branch、skip，过期页直接丢弃。缓存写入用 `skip` 截断后追加，可见行由缓存重建（含目标端 working tree 行），避免乱序或重复页污染列表。
- 重置：`loadCommits` 清空可见提交与加载状态；切分支、过滤变化、搜索重置、`r` 重调用它。切回已缓存分支时只展示第一页（多余行留在缓存，滚动时再请求）。
- 触发：`maybeMoreCommits` 在光标接近底部、已加载不足一屏、或滚轮滚动到已加载底部时触发；`G` 跳到已加载末尾并触发；窗口 resize 变高时触发补满。`loadingMore`/`pendingSkip` 防止重复请求。
- `r` 键：`pickerReload` 重建 picker（保留 branch/filter/searching），重读分支与当前分支第一页，异步结果落地后恢复光标索引。
- 未加载区不显示占位行：滚轮滚到已加载底部即请求下一页，加载中状态栏显示 `loading commits…`。

## Risks / Trade-offs

- 快速滚动时可能并发请求多页；由 `loadingMore` 与 gen 校验保证只有合法页写入，缓存按 skip 对齐。
- 矮终端页小、请求次数多；每次仅取可见行数，避免启动拉取过多历史。
