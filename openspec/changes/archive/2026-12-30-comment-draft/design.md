# Design: comment review 与 mark list 增强

## Context

- `cmd/diffwalk/comment.go`：`resolveCommentScope`（Open 存储、deriveScope/`--scope`、`LoadComments`、`outdatedMap`）、`commentStatusType`、`filterCommentsByAuthor/Path/Text/Time`、`validateTimeFilters`、`cliStatusTypes`、`sortedCommentPaths`。
- `cmd/diffwalk/mark.go`：`resolveMarkState`（`store.OpenReadOnly`、`deriveScope`、`ListChangedOpts` + ignore 规则、`store.PathFingerprints`、`LoadMarks`、`MarkedPaths`）。
- `internal/store`：`OpenReadOnly`（DB 不存在返回 `(nil, nil)`）、`LoadMarks`、`MarkedPaths`、`LoadComments`。

## Decisions

1. `comment review` 实现在新文件 `cmd/diffwalk/comment_review.go`，方法 `(*commentCLI).cmdReview`。
   - 参数校验复用与 `summary` 相同的顺序：`parseFlagsMulti`（值标志 `base/head/compare/since/until`，布尔 `json`，多值 `status/path/author/text`）→ multi 空值 → `validateAuthorFilters`/`validateTextFilters`/`validateTimeFilters` → `cliStatusTypes` → 意外位置参数 → `--scope` 拒绝（退出 2）。
   - 范围解析、评论加载与 outdated 计算参考 `resolveCommentScope`，但使用 `store.OpenReadOnly`（同 `mark`）：DB 不存在时 db 为 nil，`LoadComments` 返回空、`outdatedMap(spec, comments)` 不依赖 db 句柄（只用 repo 与 spec refs）正常计算；存在时 `db.LoadComments(spec.key)`。
   - 变更文件列表、指纹与已读标记与 `mark` 共用同一逻辑：在 mark.go 抽出 `loadMarkStateFiles(repo, spec, sub, stderr)` 做 ignore 规则 + `ListChangedOpts` + `PathFingerprints`，mark 与 review 复用，`LoadMarks` 由调用方用各自 db 句柄完成（nil-safe）。
2. 过滤只作用于评论：`comments` 总数与每文件 counts 由过滤后的评论计算；`files` 文件行覆盖全部变更文件（按路径排序），`marks` 计数覆盖全部变更文件。
3. 文本格式（稳定，`--json` 不含格式）：
```
scope   : <key> (<mr|range>)
base    : <label>
head    : <label>
compare : <two-dot|three-dot>
comments: <total> (open O, resolved R, outdated X)
marks   : <files> files · <reviewed> reviewed · <unreviewed> unreviewed · <low> low
<reviewed|unreviewed>  <status>  <path>  comments: <open> open, <resolved> resolved, <outdated> outdated  [low]
```
空文件列表时文件区不输出行（仍输出 headers 与汇总）；`no files` 是否输出？文本最后一行固定输出 `no files` 当范围无变更文件，保持与 mark list 一致的脚本习惯。
4. `mark list --stale`：`stalePaths(stored, marked)` 返回按字典序稳定排序的 `stored` 中不在 `marked` 的路径（`marked` 是当前变更文件且指纹匹配的已读集合；stored 由 `db.MarkedPaths` 读出）。`markStaleResult{Scope,Base,Head,Compare,Total,Stale bool,Paths []string}`，`Stale` 恒为 true（字段可省略与否：保留以区分）。
5. `mark list --scope KEY`：`store.OpenReadOnly` 打开后 `MarkedPaths(key)`；不推导范围、不需要 repo 的变更列表（但仍需 `discoverFromDir`/`deriveScope`？——不需要：只按 key 读库。但从目录发现 repo 以取得 repoKey 是必须的：`discoverFromDir(c.dir)` 后 `OpenReadOnly(repo)`，不调用 `deriveScope`）。`markStoredResult{Scope,Stored bool,Total,Paths}`。
6. 错误退出码：参数/互斥/`--scope`+`--stale` 等用法错误 2；repo 发现/存储打开/范围推导失败 1；JSON 编码失败 1。
7. 只读保证：`comment review` 与所有 `mark list` 变体都不得创建 `DIFFWALK_HOME` 目录或 DB 文件（测试覆盖）。
