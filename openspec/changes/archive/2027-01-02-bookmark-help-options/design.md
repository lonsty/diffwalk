# Design

## 决策

- 参考：同项目 `mark`、`config`、`ignore`、`comment`、`stats`、`doctor` 的结构化帮助；clap/gh 的 OPTIONS 与 COMMANDS 分节风格。
- `bookmarkDoc()`、`bookmarkSubDoc(sub)` 返回 `usageDoc`；`bookmarkUsage = bookmarkDoc().render()`，未知子命令回退组文档。
- `COMMANDS` 从 `bookmarkSubSummaries` 派生（单一来源）；`OPTIONS` 用 `usageDef` 对齐；各子命令 `OPTIONS` 只列自己接受的 flag（list = json/jsonl/scope/path/side/sort/reverse/base/head/compare；add/remove = path/new/old/stdin/dry-run/json/base/head/compare；clear/prune = dry-run/json/base/head/compare；checks = json/jsonl/scope/path/sort/reverse/base/head/compare）。
- `NOTES` 保留：bookmarks 存储与锚点、list 输出/排序/侧过滤/scope、add/remove 幂等与 --stdin JSONL、clear/checks/prune 语义、只读不建库、以及 `-h/--help` 说明。

## 边界

- 不改 bookmark 子命令行为、输出/JSON/JSONL 形状与退出码。
- 不改其它命令组帮助、帮助渲染/配色/换行管线。
