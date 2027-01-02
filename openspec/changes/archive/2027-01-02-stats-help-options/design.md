# Design

## 决策

- 参考：同项目 `comment list --help` 的 `USAGE` / `OPTIONS`（`usageDef` 两列对齐）/ `NOTES` 结构，以及 clap、gh 的选项表风格。
- 新增 `statsDoc() usageDoc` 取代 `legacyGroupDoc`；`statsUsage = usageDocText(statsDoc())`（或在变量初始化时渲染，与其他结构化 doc 一致）。
- OPTIONS 行使用 `usageDef(key, desc)`，key 用代码实际接受的写法（`--depth N`、`--sort KEY` 等）；说明文字尽量沿用旧 NOTES 原文，只去掉旧的手工缩进。
- NOTES 保留：只读（store 只读打开、不创建 db）、二进制/未跟踪文件计 0 行、无变更输出 `no files` 退出 0。
- `legacyStatsUsage` 仅作为生成 USAGE synopsis 的源（或直接内联 USAGE 字符串）；`usage_format_test.go` 对宽 synopsis 的检查改用 `statsDoc().Usage[0]` 或保留常量。

## 边界

- 不改 stats 的 flag 解析、输出文本/JSON/JSONL 格式与退出码。
- 不改其他命令组的帮助文档。
- 不改帮助渲染/配色/换行管线。
