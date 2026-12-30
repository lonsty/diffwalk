# Tasks

## 1. 实现

- [x] 1.1 `internal/ui/model.go`：`reviewedFilter` 新增 `filterOutdated`、`next` 循环与 `label`；`rebuild()` 与 `counts()` 的可见性分支；`rebuildIfCommentedFilter` 覆盖 outdated。
- [x] 1.2 `internal/ui/tree.go`：空态文案与提示；`keymap.go` 的 `tree-review-filter` 描述/Notes；重新生成 README 键位块。
- [x] 1.3 README 评审过滤段落补充 outdated 档位。

## 2. 测试与校验

- [x] 2.1 `internal/ui/tree_outdated_filter_test.go` 覆盖循环、可见性、空态、评论改动联动、文档键位。
- [x] 2.2 参考统计测试 `count_noun_stats_test.go`/`tree_base_cache_test.go` 参考实现与枚举同步。
- [x] 2.3 CI 等价检查 + `openspec validate tree-filter-outdated-cycle --strict` + `/code-review medium` 修正。

## Workflow follow-up

- worktree → `/code-review` medium → 修正 → spec 同步/归档 → squash push → 清理。
