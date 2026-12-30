# Design

## 解析

`parseFlagsMulti` 的 `addMulti` 对 `author` 保留整值并 trim；`text` 同样不按逗号切分，但**原样保留**（不 trim，首尾空格有意义，空串也保留以便校验）。

`hasTextFilter(filters []string) bool` 判断是否存在 `strings.TrimSpace(v) != ""` 的值；`validateTextFilters(sub, pf) bool` 在未提供 `--text` 或 `hasTextFilter` 时通过，否则输出 `diffwalk comment <sub>: --text needs a value` 并返回 false（调用方 exit 2）。`list` 空结果的 stored-scopes 提示抑制条件复用 `hasTextFilter`，与 `filterCommentsByText` 的判定一致。

## 过滤

```go
// commentTextMatches reports whether any message body of c contains any
// pre-lowercased filter substring (lowers; blank entries skipped).
func commentTextMatches(c comment.Comment, lowers []string) bool

func filterCommentsByText(comments map[string]map[string]comment.Comment, filters []string) map[string]map[string]comment.Comment
```

`filterCommentsByText` 先把每个非全空白 filter 小写一次得到 `lowers`（全空白跳过；没有有效 filter 时直接返回原 map），再对每条消息正文 `strings.ToLower(body)` 做 `strings.Contains`；命中任意消息保留评论。

## 应用点

- `cmdList`：`parseFlagsMulti(..., []string{"status","path","author","text"})`；校验 `--text`；过滤链 `filterCommentsByText(filterCommentsByPath(filterCommentsByAuthor(...), path), text)`；空结果 stored-scopes 提示条件增加 `len(pf.multi["text"]) == 0`。
- `cmdExport`：同上过滤链 + 校验。
- `cmdSummary`：同上过滤链 + 校验。
- `cmdResolve`：`parseFlagsMulti` 增加 `"text"`；显式 ID 模式若 `__seen_text` → `--text only applies with --all` exit 2；`cmdResolveAll` 的 comments 过滤链加 text。
- usage `[--text SUBSTR]...` 写进 list/export/summary/resolve/reopen 的用法行与说明段。

## 测试

`TestCommentCLITextFilter`（`cmd/diffwalk/comment_test.go`）：
- 建多条评论（不同作者、路径、回复内容），验证 `--text` 命中根消息正文与回复正文，大小写混合、子串、多个 `--text` OR（两个值分别命中不同评论），无匹配输出 `no comments` 且无 stored-scopes 提示；
- 与 `--status open`/`--path`/`--author` 组合（AND）；`--count` 与 `--json` 条数一致；
- `summary --text` 的 `counts`/`paths` 与 `list --json` 过滤结果一致；
- `resolve --all --text` 只解决命中评论，未命中的保持 open；
- `--text=`、`--text "  "` 退出码 2；显式 ID `resolve <id> --text x` 退出码 2；
- 文本值含逗号（`--text "a,b"`）按完整字符串匹配而不是拆成两个。
