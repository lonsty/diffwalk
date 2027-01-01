# Proposal: comment review 与 summary 的未解决优先排序键

## 目标

让复核清单与汇总也能按「待处理」维度排序：`diffwalk comment review --sort` 增加 `open`、`outdated`、`unresolved`（按文件上对应评论数降序，`unresolved` = open + outdated），`diffwalk comment summary --sort` 增加 `unresolved`（按路径的 open + outdated 计数降序），与已有 `comment list --sort unresolved/open/outdated`、TUI 概览的 unresolved 语义保持一致。

## 背景

`comment list` 与 TUI comments overview 已支持 unresolved/open/outdated 排序，但 `comment review` 只能按 `comments` 总数、`mark list` 按审阅/大小排序，无法先看「还有多少未解决/过时评论」的文件；`comment summary` 也缺少 unresolved 维度（total 含 resolved）。成熟 review 工具（如 GitHub files changed、Phabricator）常把待处理评论数作为首要排序维度。

## 范围

- `fileSortKeys` 增加 `open`、`outdated`、`unresolved`；`fileSortRow` 增加 open/outdated 计数（由 `comment review` 填充），`sortFileRows` 增加对应降序分支，平手按路径；`mark list` 仍不支持这些键（无评论信息），对这些键给出仅 `comment review` 支持的退出码 2 提示。
- `cliSummarySortKeys` 增加 `unresolved`；`sortSummaryPaths` 按 `Open + Outdated` 降序，平手按路径。
- completion 的 sort 取值提示、usage 与 README 同步。
- 新增测试覆盖 review 排序（文本/JSON/JSONL）、mark list 拒绝、summary 排序（文本/JSON/JSONL/--reverse）与补全。

## 非目标

- 不改 TUI 概览排序与 `comments` 键语义（总数仍为 open+resolved+outdated）。
