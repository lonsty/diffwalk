# Design

- 新增 helpers（`cmd/diffwalk/comment.go`，与 `--path` 并列）：
  - `cliAuthorMatches(author string, filters []string) bool`：`len(filters)==0` 返回 true；对每个 filter `strings.EqualFold(strings.TrimSpace(author), f)` 命中返回 true；无命中返回 false。
- `parseFlagsMulti` 的 `addMulti` 对 key `author` 不按逗号拆分：`p.multi["author"] = append(..., strings.TrimSpace(val))` 并记录 `__seen_author`，因此含逗号的作者名可用、空白值可在命令校验时报缺值。
- `validateAuthorFilters(sub, pf)`：`__seen_author` 为真时至少一个去掉空白与逗号后非空的名字，否则 `--author needs a value` 退出码 2。
  - `filterCommentsByAuthor(comments map[string]map[string]comment.Comment, filters []string) map[string]map[string]comment.Comment`：`len(filters)==0` 原样返回；否则复制外层 map 只保留 `cliAuthorMatches(cm.RootAuthor(), filters)` 的评论。
- `cmdList`/`cmdExport`：`parseFlagsMulti` 的 multiFlags 加 `"author"`；校验顺序与 `--path` 相同（`validateAuthorFilters` 报 `--author needs a value` 退出码 2）；组合过滤：
  - `selected := filterCommentsByPath(filterCommentsByAuthor(comments, pf.multi["author"]), pf.multi["path"])`。
  - `cmdList` 的 stored scopes 提示条件加入 `len(pf.multi["author"]) == 0`。
- `cmdResolve`/`cmdResolveAll`：`parseFlagsMulti` multiFlags 加 `"author"`；非 `--all` 时若 `pf.bools["__seen_author"]` → `--author only applies with --all` 退出码 2；空值同样经 `validateAuthorFilters` 退出码 2；`cmdResolveAll` 叠加 `filterCommentsByAuthor` 后再按 `outdated` 与 `cm.Resolved == resolved` 筛选。
- 帮助文本：`commentUsage` 的 `list`/`export`/`resolve`/`reopen` 行加 `[--author NAME]...`；说明文字补充 `--author` 语义（根消息作者、大小写不敏感、可重复/逗号分隔、与 `--path` 一样仅 `--all` 用于批量）；README 命令行块和 bullet 同步（`list`/`export` 支持 `--author`，`resolve`/`reopen` `--all` 支持 `--author`，空值退出 2，过滤空结果不提示 stored scopes）。
- 测试（`cmd/diffwalk/comment_test.go` 追加 `TestCommentCLIAuthorFilter`）：
  - 用 store 直接创建 ann（human）与 Claude（claude）各自根消息的评论（复用/新增 `seedCommentAs` helper），`list --author Claude` / `--author claude`（大小写不敏感）/ `--author ann,Claude`（逗号组合）/ `--author missing`（空结果无 hint）/ 与 `--status`、`--path` 组合（AND）。
  - `--author=`、`--author " , "` 空值退出码 2 / 无匹配；`--json` 结果与 text 一致。
  - `export --author Claude` 文本只含 Claude 评论、`--json` 的 comments/ids/count 一致；`export --author missing` 正文仅范围头。
  - `resolve --all --author Claude` 只解决 Claude 的 open 评论，ann 的保持 open；`reopen --all --author Claude` 只重开 Claude 的；显式 ID 带 `--author` 退出码 2；`resolve --all --author=` 退出码 2。

## Review 修正

- usage 与 README 中 `--author` 与 `--path` 归入 `--all [...]` 分组并说明仅与 `--all` 一起使用；README 各过滤说明补上 `--author`。
- `--author` 不按逗号拆分（支持含逗号的用户名），空白/纯逗号值以 `--author needs a value` 退出码 2 拒绝，避免文档与实现不一致的死分支。
- 测试补充：含逗号作者名可匹配、`--author "ann,Claude"` 作为单个未匹配名、预置另一个有评论的范围以验证无匹配时确实抑制 `stored scopes` 提示（并先验证无过滤时会输出该提示）。
