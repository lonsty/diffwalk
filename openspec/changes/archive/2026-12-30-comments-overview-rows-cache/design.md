# Design: 可见行缓存

- 模型值拷贝简单，直接放 `[]commentRow` 字段会在 `model` 副本上重复计算；使用共享指针缓存 `*commentsVisibleCache`（初始化于 `newModel`），结构体包含 `valid bool`、`sort commentsSort`、`filter string`、`stateFilter commentsStateFilter`、`version int` 与 `rows []commentRow`。
- `commentRows` 与 `commentsVisible` 计算前检查缓存键（版本号 + 排序 + 过滤 + 状态过滤）；命中直接返回。每次 `rereadComments` 与内部评论修改递增版本（或直接 `invalidate`）。
- 为便于验证，缓存记录计算次数计数（仅测试断言使用）。
