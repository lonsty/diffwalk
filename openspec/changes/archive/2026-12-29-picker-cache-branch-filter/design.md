# Design

## Context

`visibleBranches()` 无缓存：`filter != ""` 时每次都遍历全部分支做 `fuzzyScore` 并用 `sort.SliceStable` 排序。调用点分布在渲染、页脚 `matched/total`、鼠标命中、视口同步、`loadCommits`、`branchDefault` 等处。`p.branches` 只在 `newPicker` 构建（picker 重建）和 `pickerReload` 重新加载时变化，`filter` 只在文本输入/清空/重载处变化。

## Goals / Non-Goals

**Goals:**

- 相同查询与分支列表下只计算一次匹配排序，结果逐项一致。
- 缓存失效覆盖所有改 `filter`、改 `branches` 的入口。

**Non-Goals:**

- 不改模糊匹配规则与排序代价。
- 不缓存 commit 列（已有 `commitCache` 分页缓存）。

## Decisions

- 在 `pickerState` 增加 `branchFilterCache struct { query string; valid bool; items []refItem }`（或等价字段）与 `branchesRev`（`branches` 每次重新加载后递增）。`visibleBranches` 先比较 `valid && query == p.filter && rev == p.branchesRev`，命中直接返回缓存切片；否则计算并写入缓存。
- 失效：`p.filter` 变化通过缓存里的 query 比较自然失效；`branches` 变化在 `newPicker`/`pickerReload` 中把缓存置为无效（`valid=false`）并递增 `branchesRev`，不依赖调用方逐处清理。
- 返回缓存切片时不做修改（调用方只读），避免复制开销；如需防止外部 append 影响缓存，返回切片头即可（现有调用方都不修改）。
- 备选：只缓存长度/计数 → 渲染仍重算排序；完整结果缓存更直接。

## Risks / Trade-offs

- [缓存切片被调用方修改] → 现有调用方均只读遍历/索引；测试验证多次调用结果一致。
- [p.filter 直接赋值与缓存比较] → 缓存键即 filter 字符串本身，天然一致。

## Open Questions

（无）
