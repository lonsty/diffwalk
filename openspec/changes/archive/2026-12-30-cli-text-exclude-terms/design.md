# Design

## 决策

- `comment.go` 辅助函数：`cliIsExcludeTerm(v string) (needle string, ok bool)`：
  值以 `!` 开头且 `strings.TrimSpace(strings.Trim(v[1:], "!")) != ""` 时返回 `v[1:]` 与
  true（保留首尾空格，与 `--text` 原样语义一致）；裸 `!`、`!!` 与 `"! "` 作为字面包含词。
  `internal/claude` 的 `Session.MatchQuery` 同步该判定。
- `commentTextMatches(c, lowers)` 改为 `commentTextMatches(c, include, exclude []string)`：
  任意消息正文（不区分大小写）包含任一 include 词（include 为空时视为全部命中）且不含
  任一 exclude 词；空词跳过。
- `filterCommentsByText` 拆出 include/exclude 列表后过滤；纯排除（include 为空、exclude 非空）
  时仍过滤。`hasTextFilter` 改为 `hasTextFilter` 返回任一非空白值（含 `!word`；原实现已如此）。
- `scopeMatchesQuery(si, terms)`：遍历 terms，`isExcludeTerm` 词命中 hay 即 false，包含词
  不命中即 false；hair 为 lower(key + " " + kind + " " + mode)。
- 测试：`cmd/diffwalk/comment_text_exclude_test.go` 覆盖 list/export/summary/review/send（--dry-run，
  用真实 fake session fixture 断言 count）/resolve --all/reopen --all/delete --all 的排除、
  组合（include OR + exclude AND）、裸 `!`/`!!` 与 `"! "` 字面词、`--text=!wip` 合法、
  `--text !zzz` 全保留、scopes --match 排除、--prune --match 排除；`internal/claude`
  增加 `MatchQuery` 的 `!` 字面词与排除回归测试。
- 文档：`commentUsage` 中 `--text` 与 `--match` 段落补充 `!term excludes`；README
  Comment CLI 相应两处补充；spec delta `comment-cli`（ADDED Requirement）。

## 边界

- 维持 `--text` 原样保留（不 trim、不按逗号切分）：`--text " !x"` 以空格开头不触发排除
  （词首必须是 `!`），`--text "!x"` 触发排除。
- 多包含词仍 OR；一个包含词和排他词组合即 `(A OR B) AND NOT C`。
