# Proposal

## Why

`diffwalk doctor --help` 仍由旧版长段文字转换而来，行为说明、选项说明、检查项列表全部挤在 `NOTES` 一段：选项（`--json`/`--jsonl`）没有独立的 `OPTIONS` 分区和定义列对齐，检查项顺序与退出码也埋在长段落里；相邻的 `comment` 组与刚改好的 `stats` 已是 `USAGE` + `OPTIONS` + `NOTES` 结构（clap/gh 风格），`doctor` 应保持一致。

## What Changes

- `doctorUsage` 改为结构化 `usageDoc`：标题 `diffwalk doctor — check the runtime environment (read-only)`、`USAGE`、新增 `OPTIONS` 分区（`--json`、`--jsonl` 用 `usageDef` 对齐）、`CHECKS` 分区按固定顺序逐行列出 11 个检查项（version、git、delta、repo、ignore、store、bookmarks、claude、env、config、history，说明沿用原文）、`NOTES` 只保留 `<name>  <status>  <detail>` 输出格式、退出码、只读保证与 `--json` 形状等说明。
- 渲染在打印时按当前 `COLUMNS` 换行（`doctorUsage` 存 `doctorDoc().render()`，与 stats 一致）；`diffwalk help doctor` 与 `doctor --help` 逐字节一致。
- 测试：更新 `help_sections_test.go` 的 doctor 期望加入 `OPTIONS`、`CHECKS` 与检查项；新增 `doctor_help_test.go` 校验分区、选项/检查项行与 COLUMNS 60/80/120 换行。
- 更新 `cli-help` spec。

## Impact

只改 `diffwalk doctor --help` 的展示结构；doctor 的检查逻辑、输出文本/JSON/JSONL 与退出码不变，其它命令组帮助不变。
