# Design

## 决策

- 参考：同项目 `ignore`（刚重构）、`comment`、`stats`、`doctor` 的结构化帮助；clap/gh 的 OPTIONS 与 COMMANDS 分节风格。
- `configDoc()`、`configPathDoc()`、`configShowDoc()`、`configInitDoc()`、`configSetDoc()`、`configUnsetDoc()` 返回 `usageDoc`；`configUsage = configDoc().render()`，`configSubDoc(sub)` 分发，未知子命令回退组文档。
- `COMMANDS` 从 `configSubSummaries` 派生（单一来源，避免摘要漂移）；`OPTIONS` 用 `usageDef` 对齐；各子命令 `OPTIONS` 只列自己接受的 flag（核对 parseFlags：path/show = json,jsonl；init = 无；set/unset = json,jsonl,dry-run）。
- `NOTES` 保留：path/show 只读、坏配置 exit 1；init/set 不覆盖/原子写；set 校验 KEY/VALUE；unset 未知键 exit 2；`--json` 形状（show: {"path","exists","settings":{key:{"value","source"}}}；set/unset: {path,key,value,changed}/{path,keys,removed,changed} 加 dryRun）；`--jsonl` 不能配 `--json`；以及 `-h/--help` 说明。

## 边界

- 不改 config 子命令行为、输出/JSON/JSONL 形状与退出码。
- 不改其它命令组帮助、帮助渲染/配色/换行管线。
