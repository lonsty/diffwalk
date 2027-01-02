# Design

## 决策

- 参考：同项目 `config`、`ignore`、`comment`、`stats`、`doctor` 的结构化帮助；clap/gh 的 OPTIONS 与 COMMANDS 分节风格。
- `markDoc()`、`markSubDoc(sub)` 返回 `usageDoc`；`markUsage = markDoc().render()`，未知子命令回退组文档。
- `COMMANDS` 从 `markSubSummaries` 派生（单一来源）；`OPTIONS` 用 `usageDef` 对齐；各子命令 `OPTIONS` 只列自己接受的 flag（核对 parseFlags：list = json/jsonl/count/reviewed/unreviewed/low-attention/path/sort/reverse/limit/offset/ignore-whitespace/no-ignore-whitespace/base/head/compare/stale/scope；add/remove = all/path/stdin/null/dry-run/json/base/head/compare；clear/prune = dry-run/json/base/head/compare）。
- `NOTES` 保留：marks 存储与指纹失效、list 的输出/计数/排序/分页/互斥、add/remove/clear/prune 语义、`--stdin` 格式、`--dry-run` 不建库、以及 `-h/--help` 说明。

## 边界

- 不改 mark 子命令行为、输出/JSON/JSONL 形状与退出码。
- 不改其它命令组帮助、帮助渲染/配色/换行管线。
