# Design

- `func (c *commentCLI) cmdSummary(args []string) int`：
  - `parseFlags(args, []string{"scope", "base", "head", "compare"}, []string{"json"})`。
  - `len(pf.pos) > 0` → `unexpected argument` 退出码 2。
  - `resolveCommentScope("summary", pf)` 得到 repo/db/spec/comments/outdated/known。
  - 汇总：遍历 `comments` 每个 path（sorted keys），对每个评论按 `commentStatusType(cm.Resolved, known && outdated[path][id])` 归入 open/resolved/outdated 并累加 `commentCounts`（`comment.Counts` 结构与 `FormatCounts` 对齐；检查其字段名与构造函数）。
  - 文本：
    ```
    scope: <spec.key>
    total: N (open X, resolved Y, outdated Z)
    ```
    若 `!known`：第二行用 `total: N (open X, resolved Y) · outdated unknown`，outdated 计 0。
    然后每个非空路径排序一行：`<path>  total N · open X · resolved Y · outdated Z`。
  - JSON：新类型 `cliSummary{Repo, Scope, Base, Head, Compare string; OutdatedKnown bool `json:"outdatedKnown"`; Counts cliCounts `json:"counts"`; Paths []cliPathCounts `json:"paths"`}`，`paths` 空时为 `[]`；`cliCounts{Total, Open, Resolved, Outdated int}`。
- 帮助文本/README：usage 行加入 summary，说明文本一句话。
- 测试（`comment_test.go` 追加 `TestCommentCLISummary`）：空范围文本与 JSON；多文件多状态（open/resolved/outdated 需用非匹配 quote 造 outdated 或直接走 scope key 未知场景）；`--scope` 未知 outdated → `outdatedKnown:false` 且 `--json` 仍列出 count；`--json` 字段与文本一致；多余位置参数退出码 2；`summary` 不修改数据库（复用 ListDoesNotMutate 风格或对比 db 文件）。

## Review 修正

- 保持 `commentEntry` 与 `cmdScopes` 原有 doc 注释紧贴各自定义，为 `sortedCommentPaths`、`cmdSummary` 补独立注释。
- `!known` 时文本总计按 `open+resolved` 计算（与文字 identity 一致），去掉不可达的 `cnt.Total()==0` 分支。
- 帮助/README 的范围推导说明补上 `summary`。
- 测试检查第二次 `summary --json` 的退出码与 `Unmarshal` 错误及路径数量；不修改数据库断言改为字节、mtime 与大小任一不同即失败。
