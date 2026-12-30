# Design

## 枚举与循环

```go
const (
    filterAll reviewedFilter = iota
    filterUnreviewed
    filterReviewed
    filterWithComments
    filterOutdated
)
```

`next(dir)` 正序：all→unreviewed→reviewed→commented→outdated→all；`dir<0` 反向：all→outdated→commented→reviewed→unreviewed→all。`label()` 对 `filterOutdated` 返回 `"outdated"`。

## 可见性

- `model.rebuild()` 的 `keep(f)` switch 增加 `case filterOutdated: if m.fileCommentCounts(f.Path).Outdated == 0 { return false }`。
- `model.counts()` 的 switch 同样增加该分支，保持标题统计与可见行一致。
- `viewTree` 空态分支 `m.revFilter != filterAll && len(m.rows)==0 && visibleIgnoringRev > 0` 增加 `filterOutdated → head="no outdated files", dim="the tree shows only files with outdated comments"`。

## 评论变更联动

`rebuildIfCommentedFilter`（评论新增/删除/解决/重锚后调用）在 `m.revFilter == filterWithComments || m.revFilter == filterOutdated` 时 `m.rebuild()`；outdated 迁移（reattach 等）后也会重建。

## 文档与键位

`keymap.go` 的 `tree-review-filter`：Keys `u U`，Long `"filter files by review state: all / unreviewed / reviewed / commented / outdated (U cycles backwards)"`，Notes 更新。`UPDATE_README=1 go test ./internal/ui -run TestReadmeKeymapUpToDate` 重生成 README 键位块。README 的 Review-state filter 段落描述第五档（files with outdated comments）。

## 测试

`internal/ui/tree_outdated_filter_test.go`:
1. `u` 四次从 all 到 outdated、再 `u` 回 all；`U` 反向一步到 outdated。
2. 三个文件（有 outdated 评论、仅 open 评论、无评论）在 `filterOutdated` 下仅显示第一个；`counts()` 与 `rows` 一致；标题含 `outdated only`、页脚 `filter: outdated`。
3. 空态：仅 open 评论文件时过滤 outdated 显示 `no outdated files` 与 `u show all files`。
4. 评论改动联动：在 outdated 过滤下解决/删除该评论后行从树中消失；`rebuildIfCommentedFilter` 触发。
5. 键位帮助与 README 含 `outdated` 过滤文案。
