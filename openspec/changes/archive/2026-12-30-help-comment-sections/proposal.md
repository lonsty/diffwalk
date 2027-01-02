# Proposal

## Why

第 1 轮把顶层 `diffwalk --help` 改成分区布局并新增 `diffwalk help`，但各命令组（尤其 `comment` 291 行、`mark` 76 行、`bookmark` 80 行、`stats` 63 行）仍是“usage 行堆 + 散文段落”的混合体：
`diffwalk comment --help` 先是 24 行超长 synopsis，随后 230 行无标题散文（flag 语义埋在段落中），`diffwalk comment list --help` 打印整组 291 行。
成熟 CLI（`git help`、`gh <cmd> --help`、`cargo --help`、`kubectl --help`、`rustup help <sub>`）给出的是“该子命令的 USAGE + OPTIONS 定义表 + 必要的说明”；
组帮助是各子命令一行摘要表。

## What Changes

- 新增共享用法构建器 `usageDoc`（标题行、`USAGE` 行、带标题的段落、`OPTIONS` 定义行、`COMMANDS` 表、`EXAMPLES`），统一渲染为纯文本后交给现有 `formatUsage` 按 `COLUMNS` 换行。
- 为 `comment` 全部子命令（list/export/sessions/send/scopes/summary/review/show/reply/edit/add/move/resolve/reopen/delete）建立结构化帮助：
  - `diffwalk comment --help` / `help comment` → 组总览：`USAGE` + `COMMANDS`（每子命令一行摘要）+ `GLOBAL OPTIONS`（公共筛选/范围 flag 定义）+ `WRITE COMMANDS` 说明；
  - `diffwalk comment <sub> --help` / `help comment <sub>` → 该子命令的 `USAGE` + `OPTIONS`（逐 flag 定义行）+ 行为说明段（从现有散文拆出）；
  - 未识别子命令的报错仍附组总览 usage。
- `mark`、`bookmark`、`stats`、`ignore`、`config`、`doctor`、`completion` 同样改为 `usageDoc` 生成的组总览（`USAGE` + `COMMANDS` 摘要 + 定义段），保留现有全部语义文本（不删信息）。
- `help` 子命令把子话题传给命令组：`diffwalk help comment list` 输出与 `diffwalk comment list --help` 相同。
- 补全/README 同步；新增 cli-help 需求与测试（每组 --help 含 USAGE/COMMANDS，子命令 --help 只含该子命令 usage 与 OPTIONS，宽度不超限）。

## 影响

纯帮助文案重构；命令行为、退出码、JSON 输出不变。
