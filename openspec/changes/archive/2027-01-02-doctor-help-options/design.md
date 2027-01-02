# Design

## 决策

- 参考：同项目 `comment` 组与 `stats` 的 `USAGE` / `OPTIONS`（`usageDef` 两列对齐）/ `NOTES` 结构，以及 clap、gh 的 option/检查项表风格。
- `doctorDoc() usageDoc` 取代 `legacyGroupDoc`；`doctorUsage = doctorDoc().render()` 保留原始文本，打印时 `usageTextFor` 按当前宽度换行与配色。
- `CHECKS` 分区用 `usageCommand(name, summary)` 对齐列出 11 个检查项（顺序与 doctor 实际执行顺序一致），行宽与 OPTIONS 两列风格统一；`usageDefDescCol` 增加 COMMANDS/CHECKS 风格的小写命令键识别（`isUsageCommandKey`），使换行续行对齐说明列（同时修正 comment 组 COMMANDS 行的换行对齐）。
- `OPTIONS` 行使用 `usageDef("--json", ...)`、`usageDef("--jsonl", ...)`；说明沿用旧 NOTES 原文并补充 / 调整措辞。
- `NOTES` 保留输出格式、退出码（0/1/2）、只读保证（不创建数据库/目录、不运行写 git 命令）、`--json` 与 `--jsonl` 形状与互斥。

## 边界

- 不改 doctor 的检查项实现、输出顺序、文本/JSON/JSONL 形状与退出码。
- 不改其他命令组帮助、帮助渲染/配色/换行管线。
