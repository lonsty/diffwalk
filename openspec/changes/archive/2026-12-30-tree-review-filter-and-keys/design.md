# Design

- `internal/ui/model.go`：
  ```go
  const (
      filterAll reviewedFilter = iota
      filterUnreviewed
      filterReviewed
      filterWithComments // files with any comment (open/resolved/outdated)
  )
  ```
  `next(dir)` 正向：all→unreviewed→reviewed→withComments→all；反向：all→withComments→reviewed→unreviewed→all。
  `label()`：withComments → "commented"。
- `rebuild()` `keep`：
  ```go
  case filterWithComments:
      if m.fileCommentCounts(f.Path).Total() == 0 { return false }
  ```
  注意 `fileCommentCounts` 读 `m.comments`（reload 后已加载），`rebuild` 在评论变更后会由 `rereadComments`/`apply*` 触发吗？检查现有评论变更后树行计数更新的路径：`rebuild` 不一定在每次评论写入时被调用；树行计数在 `renderRow` 实时读 `fileCommentCounts`。但过滤后的 `m.tree`/`m.rows` 是缓存结构，评论新增/删除/解决后若没有 `rebuild()`，commented 过滤的可见集合会过期。
  - 解决：在评论变更应用点（`applyCreate`、`applyEditRoot`、`applyDelete`、`rereadComments` 后、outdated 重算后）若 `m.revFilter == filterWithComments` 调用 `m.rebuild()`（检查 `rereadComments` 调用处：reload/refresh/写入前；`apply*` 在写入后修改 `m.comments`）。为避免遗漏，加 helper `m.rebuildIfCommentedFilter()` 在这几处调用；同时 `treeReviewed` 现有 `if m.revFilter != filterAll { m.rebuild() }` 已覆盖非 all 的切换。
  - 检查 `syncReviewed`/标记变更是否影响评论计数：不。
- `tree.go` `emptyTreeLines`：
  ```go
  if m.revFilter != filterAll && len(m.rows) == 0 && visibleIgnoringRev > 0 { ... }
  ```
  改为：
  ```go
  if m.revFilter != filterAll && len(m.rows) == 0 && visibleIgnoringRev > 0 {
      head, dim := ...
      switch m.revFilter {
      case filterUnreviewed: head, dim = "no unreviewed files", "the tree shows only unreviewed files"
      case filterReviewed: head, dim = "no reviewed files", "the tree shows only reviewed files"
      case filterWithComments: head, dim = "no commented files", "the tree shows only files with comments"
      }
      return []string{fg(Body, head), fg(Dim, dim), fg(Faint, "u show all files")}
  }
  ```
- `keymap.go` `tree-review-filter` Long: `filter files by state: all / unreviewed / reviewed / commented (U cycles backwards)`；`Notes` 可加 `  (commented: files with any comment, including resolved and outdated)`（对应 README 的 Long 会同步）。
- 参考测试 `refRebuildTree`：`case filterWithComments: if len(m.comments[f.Path]) == 0 { continue }`? 模型用 `fileCommentCounts(path).Total() > 0`，在测试模型里 `m.comments` 已含评论（含 outdated 由 `outdatedComments` 标记，不影响 Total；Total = open+resolved+outdated 即评论条数 = len(byFile)）。所以在参考与实现里都可以用 `len(m.comments[f.Path]) > 0` 等价——实现用 `m.fileCommentCounts(f.Path).Total() > 0` 保持语义，参考用 `len(m.comments[f.Path])==0` 跳过（检查 `commentCounts.Total` 是否等于 `len(byFile)`：`CommentCounts` 每个评论归一类，是的）。注意 `m.comments` 访问需要模型有该字段（`commentState` 内嵌），`refRebuildTree(m model)` 可直接读。
- 测试 `TestTreeCommentedFilter`（`internal/ui/tree_commented_filter_test.go`）：
  - 用 `model{}` + files 3 个（a.go 有评论、b.go 无评论、lock 有评论且 low-attention），`m.comments` 填 map，`m.revFilter = filterWithComments; m.rebuild()`；断言 rows 仅包含 a.go（及 showAll 时 lock）。
  - `u`/`U` 循环：四次 `u` 回到 all 且顺序为 all→unreviewed→reviewed→commented→all；`U` 反向 all→commented。
  - `m.revFilter.label() == "commented"`，树标题（`m.headerTitle()` 或 `m.pageSpec().TitleSegs`）含 `commented only`，footer hint 含 `filter: commented`。
  - 空态：所有文件无评论 → `emptyTreeLines` 含 `no commented files` 与 `u show all files`；viewTree 不 panic。
  - 评论写入后可见集合刷新：`filterWithComments` 下给无评论文件 `applyCreate` 后它出现在 `m.rows`（验证 rebuildIfCommentedFilter）。
  - 组合：`m.filter = "pkg"` 与 commented AND。

## Review 修正

- `counts()` 增加 `filterWithComments` 分支，标题的 files/reviewed 计数与 commented 过滤后的可见行一致。
- `deleteCommentByID`（outdated 模式删除路径）末尾调用 `rebuildIfCommentedFilter()`，删除最后一条评论后树行随之移除。
- `jumpUnreviewed` 对 commented 过滤同样提示 `no unreviewed files shown · u changes the filter`。
- 空态第二行改为 `the tree shows only files with comments`（与规格一致）。
- `rereadComments` 仅在文件评论存在集合变化时重建（`commentPresenceChanged`），并去掉 `applyReloadOutdated` 中与 reload 重复的重建。
- `revFilter` 字段注释更新为四态；测试补齐计数、n 提示与 outdated 删除路径。
