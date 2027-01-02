# Proposal

## Why

`diffwalk ignore --help` 与各子命令（`ignore check --help` 等）仍由旧版长段文字转换而来：`--stdin`、`--null`、`--quiet`、`--source`、`--count`、`--jsonl` 等选项全部埋在 `check/rules/path/init` 的说明段落里，没有 `OPTIONS` 定义列；`ignore check --help` 还会把整份组说明（其它子命令的段落）都倒出来。同仓库 `comment` 子命令、`stats`、`doctor` 已是 `USAGE` + `OPTIONS` + `NOTES`（clap/gh 风格），`ignore` 组应保持一致并让每个子命令的帮助只讲自己。

## What Changes

- `diffwalk ignore --help` 改为结构化 `usageDoc`：标题、`USAGE`（4 条子命令 synopsis）、`COMMANDS`（4 行摘要，沿用值）、`OPTIONS`（列出各子命令共用的 `--json`、`--jsonl` 与子命令专属选项分组说明，按 `usageDef` 对齐）、`NOTES`（分层规则：全局 ignore 配置和仓库 `.diffwalkignore` 叠加、只读保证、退出码、`--json` 形状与互斥）。
- 各子命令 `ignore <sub> --help` / `diffwalk help ignore <sub>` 改为独立结构化文档：`check`（`--stdin`、`--null`、`--json`、`--jsonl`、`--quiet`）、`rules`（`--source`、`--count`、`--json`、`--jsonl`）、`path`（`--json`、`--jsonl`）、`init`（`--repo`），各自只包含自己的 `USAGE`/`OPTIONS`/`NOTES`，不再倾倒其它子命令段落。
- 渲染在打印时按当前 `COLUMNS` 换行（`ignoreUsage = ignoreDoc().render()`，子文档通过 `ignoreSubDoc(sub)` 返回 `usageDoc` 由调用方 `usageDocTextFor` 渲染）。
- 测试：更新 `help_sections_test.go` 的 ignore 期望加入 `OPTIONS` 与选项键；新增 `ignore_help_test.go` 校验组与四个子命令帮助的分区、选项行与互斥（子帮助不出现其他子命令段落），并覆盖 COLUMNS 60/80/120 换行；同步 `cli-help` spec。

## Impact

仅 `diffwalk ignore` 系列帮助的展示结构；`ignore` 各子命令运行行为、输出文本/JSON/JSONL、退出码与 flag 解析不变，其它命令组帮助不变。
