# Design

- 复用 `repo.FileDiff(spec.mode, spec.baseRev, spec.head.Rev(), path, oldPath, false)`（与 TUI/`--include-patch` 同源）取每个变更文件的原始统一 diff 文本；文件列表来自 `changedFilesForSpec`（按路径升序）。
- 解析 hunk 行：跟踪 `newLine`/`oldLine`（`@@ -a,b +c,d @@`），对每行判断锚点 key `(old, new)`：
  - ` ` 上下文：old=oldLine,new=newLine；
  - `+` 新增：old=0,new=newLine；
  - `-` 删除：old=oldLine,new=0；
  与 `comment.AnchorKey(old,new)` 对照，把该行的评论块输出到行后。评论按 `comment.ID` 排序（用 `CreatedAt` 次要排序）。
- 选择集复用 `exportSelection(filtered, outdated, known, filterSet, includeResolved)`；但 `--diff` 默认（无 `--status`）应输出所有 open 评论（与 export 默认集相同：outdated 排除）；`--status` 过滤按三态；`--include-resolved` 放宽 resolved。与 Markdown 一致。
- 评论块格式：缩进无（行首）：`  >> comment <id> [<status>[ (outdated)]] <author>: <single-line body>`，多行以 ` ↵ ` 连接；`resolved` 时 status 为 `resolved`；outdated 追加 ` (outdated)`。
- `--diff` 与 `--json`、`--include-patch`、`--out` 互斥（退出 2）；`--scope` 显式范围：`--diff` 退出 1 说明 `--diff needs the change set derived from the work tree (drop --scope or pass --base/--head)`（`--diff` 不写文件，`--out` 仅 Markdown）。
- 其他参数校验顺序与 `cmdExport` 相同。
