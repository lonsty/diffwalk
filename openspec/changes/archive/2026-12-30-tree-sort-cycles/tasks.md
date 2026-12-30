# Tasks

## 1. 实现

- [x] 1.1 `internal/diff/diff.go`：`SortOrder`、`SortTree`（目录优先、changes 降序、status 序、平局名称、不改输入）。
- [x] 1.2 `internal/ui`：`changeListState.treeSort`/`baseTreeSort`、`rebuild` 按排序构建且缓存键含排序、`treeSortKey`（循环 + 光标保持）。
- [x] 1.3 `internal/ui/keymap.go` `tree-sort` 条目；`pagespec.go` 树 idle hint 动态 `sort: …`；`hint_builder_test.go` 参考函数同步。
- [x] 1.4 README 树说明段 + `UPDATE_README=1` 重新生成 keys 块。

## 2. 测试与校验

- [x] 2.1 `internal/diff` 排序测试（三态、目录优先、平局、不改输入、prune 保序）。
- [x] 2.2 `internal/ui/tree_sort_test.go`（循环、顺序断言、过滤组合、光标保持、缓存失效、hint、文档一致性）。
- [x] 2.3 CI 等价检查 + `openspec validate tree-sort-cycles --strict`。

## Workflow follow-up

- worktree → `/code-review` medium → 修正 → spec 同步/归档 → squash push → 清理。
