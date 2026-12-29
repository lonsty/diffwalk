# Design

- 状态字段：`reviewedFilter` 枚举 `filterAll`/`filterUnreviewed`/`filterReviewed`，存入 `changeListState`。
- 可见性：`rebuild()` 中现有循环（低关注 + 路径）增加已读条件：
  - `filterUnreviewed`：跳过 `f.Reviewed`；
  - `filterReviewed`：跳过 `!f.Reviewed`。
  目录 `Files/Reviewed` 由 `diff.Annotate` 在过滤后的树上计算，与现有低关注/路径过滤语义一致。
- 按键：`u` 循环 `all → unreviewed → reviewed → all`；`tree-reviewed-filter` keymap 条目（`Keys: "u"`，help/README/--help 同步，`Usage: true`），在 `tree.go` 的 `treeFilterReviewed` 处理方法中切换并 `m.rebuild()`，保留 cursor 合理夹取（`refreshRows` 已夹取）。
- footer 提示：现有 `tree-show-hidden` 动态文案模式可参照；新增 `tree-filter-mode` 动态 hint（`u` 键 + 当前过滤名称：未过滤不显示或显示 `filter`）。为减少 footer 拥挤，可在 `u` 启用时显示 `u all/read/unread`？简单：`m.hintDescFor("tree-filter-reviewed", label)`，label = `all`/`unread`/`read`。
- 空状态：`emptyTreeLines()` 最前检查 `len(m.files) > 0 && len(m.rows) == 0`（过滤/低关注隐藏导致）——现有逻辑已有 `filter` 分支与 low-attention 分支；若 `reviewedFilter != filterAll` 且 `len(m.rows)==0`，显示 `no <unreviewed|reviewed> files` + `u show all files`。
- 标题统计：`counts()` 按当前显示集合计数（跳过 low-attention disabled 和 reviewed-filter 排除项）；另需总数以显示 `visible/total`？为最小改动，`counts()` 保留现有语义（文件计数反映可见行集，含已读过滤），title 增加过滤后缀（当过滤启用）。
- `n`/`N` 跳转在 `m.rows` 上工作，天然遵守过滤。

验证：新增测试覆盖三态切换、可见行、目录计数、标题、空状态、reload 保持、keymap 同步（`UPDATE_README=1` 重建 README 块）。
