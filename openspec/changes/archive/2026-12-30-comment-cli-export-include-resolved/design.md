# Design

- `internal/comment/export.go`：
  ```go
  type FormatOptions struct{ IncludeResolved bool }
  func Format(...) string { return FormatWithOptions(..., FormatOptions{}) }
  func FormatWithOptions(repoName, scope string, base, head git.Ref, mode git.CompareMode, comments map[string]map[string]Comment, opts FormatOptions) string
  ```
  在收集 `items` 的循环中：`if c.Resolved && !opts.IncludeResolved { continue }`；其余排序、范围头与正文写法不变，因此 `IncludeResolved=false` 与旧 `Format` 逐字节一致。
- `cmd/diffwalk/comment.go`：
  - `exportSelection(comments, outdated, known, filter, includeResolved)`：
    - `len(filter)==0`：跳过 `isOutdated`；`if cm.Resolved && !includeResolved { continue }`。
    - `len(filter)>0`：按 `commentStatusType` 命中即保留（`--include-resolved` 不影响分类集合）。
  - `cmdExport`：`parseFlags(..., []string{"json", "include-resolved"})`；`exportSelection(..., pf.bools["include-resolved"])`；`text := comment.FormatWithOptions(..., comment.FormatOptions{IncludeResolved: pf.bools["include-resolved"]})`。
  - `comment.FormatWithOptionsCount` 返回 `(text, rendered)`（`FormatWithOptions`/`Format` 委托同一 `formatWithOptions`，`rendered = len(items)`）；提示条件：`!includeResolved && rendered == 0 && len(filterSet)==1 && filterSet["resolved"] && countCommentsIn(selected) > 0`，在计算 `text` 之后、编码 JSON 与写文件之前打印到 `c.stderr`；`--json` 模式用区分后的文案（指向 `text` 字段与 `--include-resolved`，不再建议 `--json`）。
  - `commentUsage`：export 行加 `[--include-resolved]`，说明 bullet 简述：`--include-resolved` 让默认导出与 Markdown 正文包含 resolved 线程（非 outdated）；`--status resolved` 在未加该标志时正文为空并在 stderr 提示。
- README：export 行加 `[--include-resolved]`；`export` bullet 补充行为；保留原有 “resolved threads are always skipped” 表述并限定为“默认/未加 --include-resolved”。
- 注意：未加 `--include-resolved` 时 `FormatWithOptions` 仍跳过 resolved，所以 `--status resolved` 的范围头 `comments:` 计数沿用旧行为（不把被跳过的线程算进正文计数），提示只依据选中集合非空且正文无 `### [`。
- 测试：
  - `internal/comment/export_test.go`：`TestFormatWithOptionsIncludeResolved`：含 resolved 评论的输入，`FormatWithOptions` 默认与 `Format` 相等且跳过 resolved；`IncludeResolved:true` 时正文含 resolved 线程（`### [id]`），多一条段，头部 `comments:` 计数 +1。
  - `cmd/diffwalk/comment_test.go` 追加 `TestCommentCLIExportIncludeResolved`：
    - 1 open + 1 resolved：默认 `export` 不含 resolved 正文；`export --include-resolved` 文本含 resolved 线程且头部 `comments: 2`；`--json --include-resolved` 的 `comments`/`ids`/`count` 为 2 且 `text` 等于文本输出；`--out` 文件同样包含 resolved。
    - `export --status resolved`（无标志）→ stderr 含 `resolved threads are skipped`、stdout 无正文；`export --status resolved --include-resolved` → 正文含该 resolved 线程，无提示；无 resolved 时 `--status resolved` 无提示；`--status open,resolved` 无提示（有 open 正文）? 判定：有 `### [` 即不提示（包括 resolved 未包含但 open 有正文）；`--status open,resolved --include-resolved` 两者都出现。
    - 默认导出（无 --status）未带该标志且所有选中的 open 非空时不提示。

## Review 修正

- `FormatOptions` 移到 `Format` 文档注释之前，`Format` 与 `FormatWithOptions` 文档各自准确；新增 `FormatWithOptionsCount` 返回渲染条目数，提示不再扫描 Markdown 文本（评论正文含 `### [` 不抑制提示）。
- `--json` 模式的提示改为 `the Markdown text field skips resolved threads (add --include-resolved to render them)`，不再建议已使用的 `--json`。
- `exportSelection` 文档注释更新 `includeResolved` 语义；README 的 resolved 跳过表述限定为 TUI 与未加标志的 CLI，反映 `--include-resolved`。
- 测试补充：默认导出仅含 resolved 时无提示且 `--include-resolved` 渲染；正文含 `### [` 的 resolved 评论仍提示；`FormatWithOptionsCount` 计数断言；`--json --status resolved` 使用区分文案。
