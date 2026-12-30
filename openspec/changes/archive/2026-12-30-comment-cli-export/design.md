# Design

- 公共 helper `resolveScopeAndComments(c, pf, sub) (repo, db, spec, comments, outdated, known, ok)`：抽取 `cmdList` 中打开 DB、scope 推导、`db.LoadComments(spec.key)`、`outdatedMap(spec, comments)` 的部分，供 `cmdList` 与 `cmdExport` 复用。保持错误文案前缀 `diffwalk comment <sub>:`。
- `cmdExport` flags：value `scope,base,head,compare,out`，bool `json` 不需要；multi `status`。
- 过滤：默认状态 open（未 resolved 且未 outdated；`comment.Format` 本身跳过 Resolved，但 outdated 且未 resolved 的评论 TUI 导出? 检查 TUI `exportComments` 如何过滤：见 `internal/ui/comment_export.go`。重用同样的选择规则（从 ui 包看 `exportOpenComments`）。需要确保导出与 TUI `y` 的评论集合一致：TUI 导出 open 评论（resolved 跳过；outdated 呢？检查）。实现按 TUI 规则。
- 状态：若 `--status` 给定则按 `commentStatusType` 过滤（与 list 相同）；未给定时取 TUI 的导出集合（未 resolved 且未 outdated）。`comment.Format` 按 TUI 规则跳过 resolved 评论，因此 `--status resolved` 只输出范围头。
- 输出：`comment.Format(repo.ProjectName(), spec.key, spec.base, spec.head, spec.mode, filtered)`；若 `--out` 给定写文件（并输出简短确认到 stdout），否则直接写到 stdout。`scope` 头中的 base/head/mode 取 `spec` 的对应字段（检查 scopeSpec 结构与 deriveScope）。
- 测试：`cmd/diffwalk/comment_test.go` 新增 `TestCommentExport*`：与 `comment.Format` 对照、状态过滤、`--out` 写文件、未知 `--status` 退出码 2、空范围输出头与无评论说明（与 Format 输出一致）。
