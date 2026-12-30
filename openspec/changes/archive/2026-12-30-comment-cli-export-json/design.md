# Design

- `cmdList`：`--count` 布尔标志（`parseFlagsMulti` boolFlags 加 `"count"`）；若 `--count` 与 `--json` 同时给出退出码 2；在 items 排序后、输出前：若 `count` 输出 `countNoun(len(items), "comment")` 到 stdout 并返回 0（不影响 stored scopes 提示逻辑：有 count 输出时不打印 no comments 提示）。
- `cmdExport`：boolFlags 加 `"json"`。`exportSelection(filterCommentsByPath(...))` 后：
  - 若 `--json`：构造 `cliExportResult{Repo, Scope, Base, Head, Compare, Comments []cliExportComment, IDs []string, Count int, Text string}`，其中 `Comments` 按 path/line/created/id 排序（复用与 `comment.Format` 相同的排序逻辑，或直接遍历 `selected` 排序），`Text = comment.Format(...)`。`--out` 写 JSON 文本（`json.MarshalIndent` + 换行），否则打印 JSON。
  - 注意 `cliComment` 没有 resolve 字段？有 Resolved 等；但 `toCLIComment` 需要 outdated bool / unknown；导出可用简化 `cliExportComment{ID, Path, Old, New, Quote, Blob, Resolved, Author, Source, CreatedAt, Messages}`。为保持简单复用 `cliComment`，outdated 传 `known && outdated[path][id]`，unknown `!known`。
- 测试：`TestCommentCLIListCount`（0/1/多、与 --status/--path 组合、--count --json 互斥）；`TestCommentCLIExportJSON`（字段集合、ids/count/text 一致、--out 写 JSON 文件、空范围 count 0、与 --status --path 组合）。

- 评审修正：`exportSelection` 先按 `commentStatusType`（outdated 优先于 resolved）分类再匹配 `--status`，不预先丢弃 resolved，使 `export --json --status resolved/outdated` 与 `list --json --status` 返回同一集合；Markdown 仍由 `comment.Format` 跳过 resolved 线程正文。`list` 与 `exportJSON` 共用 `commentEntry`/`sortCommentEntries` 排序助手，与 `comment.Format` 的 path/line/created/id 顺序一致。
