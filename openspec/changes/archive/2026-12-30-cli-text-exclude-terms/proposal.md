# Proposal: CLI 文本过滤与 scopes --match 支持 !term 排除

## 背景

第 290 轮前后 TUI 的过滤器与 `comment sessions --match` 已支持 `!term` 排除（空格分词、
包含词 AND、`!word` 排除），但 CLI 的 `comment --text SUBSTR`（list/export/summary/
review/send/resolve --all/reopen --all/delete --all）与 `comment scopes --match QUERY`
仍是纯包含匹配：审阅者想排除测试或“已修复”类评论时，CLI 与 TUI/会话过滤语义不一致，
无法写 `--text '!nit'` 或 `--match 'feature !old'`。

## 目标

- `--text SUBSTR` 以 `!` 开头的值（`!` 后至少一个非 `!` 字符，与 TUI `isExcludeTerm` 一致）
  SHALL 作为排除词：线程任意消息正文包含该子串（不区分大小写）即被剔除；其余值仍为
  包含词（多值之间 OR），包含词与排除词按 AND 组合；仅由 `!` 组成的值（`!`、`!!`）按
  字面包含词处理。`--text=!` 之类的值不再算空白错误（继续按现有空白规则拒绝空串）；
  纯排除过滤（没有包含词）时只要存在非空值即视为有过滤。
- `comment scopes --match QUERY` 的空格分词中 `!term` 排除 scope key/kind/mode 命中该
  子串的 scope；其余词仍为 AND 包含；bare `!` 为字面词。`--prune --match` 同规则。
- 覆盖 `list`/`export`/`summary`/`review`/`send`/`resolve --all`/`reopen --all`/
  `delete --all`（共用 `filterCommentsByText` 与 `hasTextFilter`）；新增测试
  `cmd/diffwalk/comment_text_exclude_test.go`。
- 更新 `commentUsage`、README Comment CLI 段（`--text` 与 `scopes --match` 说明）与
  `comment-cli` spec delta。

## 非目标

- 不改 `--author`/`--path`/`--status` 语义；不改变 `--text` 原样保留与不按逗号切分的约定；
  TUI 过滤已是排除语义，本次只同步 CLI。
