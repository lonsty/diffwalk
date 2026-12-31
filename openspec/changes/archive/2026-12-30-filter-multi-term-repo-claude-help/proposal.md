# Proposal: 仓库选择页 / Claude 会话 / 帮助页搜索支持多词 AND

## Why

上轮把树页与评论总览过滤升级为空格分隔多词 AND；仓库选择页、Claude 会话选择页与帮助页 `/` 搜索仍是单串子串，输入 `go proj1` 或 `tree sort` 无匹配，三个页面体验不一致。本轮把同一套 `queryTerms`/`matchesQueryTerms` 语义铺到其余列表过滤，并补齐高亮与空态提示。

## What Changes

- 共享逻辑（`internal/claude` 不依赖 ui，单独实现最小词匹配）：`claude.Session.MatchQuery` 改为按空白切分多个词，每个词必须命中 CWD（原路径或 `~` 缩写形式）、显示名或会话 ID 之一（词间 AND、词内跨字段 OR）；空/空白查询返回 true（不变）。`comment sessions --match` 复用同一规则。
- 仓库选择页 `repoPickerState.repoMatches`：按 `queryTerms(q)` 每个词都必须命中 Rel 或 Name 之一（复用 `lowerCache`，已小写，不重复 lower）；`filteredRepoNodes` 继续按行过滤；空/空白查询视为无过滤（`filtering()` 已 trim）。高亮 `renderRepoRow` 改用 `queryMatchSpans`（多词高亮）。
- 帮助页搜索：`helpKeymapLinesFor` 与 `repoStatusLegendFor` 使用多词 AND——每个词必须命中同一 keymap 条目（任一字段）或同一条 legend 行（键或描述）；帮助缓存 `helpCache` 的 key 保持原查询；空态说明更新为“space-separated terms must all match”。新增 `helpEntryMatchesLoweredTerms(i, terms)`，保留 `helpEntryMatchesLowered(i, lowerQuery)` 兼容（单词等价），`helpMatch` 改为多词（每个词命中任一字段即该词通过，所有词通过才匹配；跨字段 AND 的语义：每个词可命中不同字段）。
- Claude 会话选择页：`claudeVisibleSessions` 用新 `MatchQuery`；`renderClaudeRow` 高亮改 `queryMatchSpans`（DisplayName 与 CWD）；空态文案显示原查询。
- 测试：`internal/claude/sessions_test.go`（MatchQuery 多词、空/空白、跨字段、未命中）；`internal/ui/filter_multi_term_misc_test.go`（repoMatches 多词、过滤行、空态、高亮；Claude picker 多词与高亮；帮助页多词命中 keymap/legend、无匹配、单词语回归）；`repo_filter_cache_test.go` 增补多词查询。
- README（仓库选择页、Claude 选择页、帮助页说明）、keymap 描述（`repo-filter`、`claude-filter`、`help-search`）与 spec delta（`terminal-ui`、`repo-picker`、`comment-cli`）更新。

## Assumptions

- `queryTerms` 在 ui 包内已存在（上轮新增），claude 包单独实现等价的小写切分，不引入包间依赖。
- 帮助页搜索的多词语义为“每个词命中该条目任一字段”（词间 AND），与评论总览一致。
