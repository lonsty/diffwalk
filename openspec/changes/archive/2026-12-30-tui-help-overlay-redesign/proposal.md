# Proposal

## Why

第 1/2 轮重做了 CLI `--help`（分区、配色、子命令级帮助），但 TUI 里 `?` 打开的帮助页仍是旧布局：
- 分区标题是整行 `── name ───...` 横线，10 个分区之间只有空行，视觉层次弱；
- 每行键位和描述挤在一起（键列粗、描述正文），普通散文式长描述（例如 navigation 的 20 行 input-edit 条目）没有层级；
- 没有任何"如何搜索/如何关闭"的入门提示，第一次打开只看到 213 行纯键表；
- 分区标题不能跳转，想往 `diff` 或 `comments` 里找键只能一路滚，或手动输入搜索词。

成熟应用（k9s `?`、lazygit `?`、tig `?`、gh-dash）在帮助 overlay 里：顶部有标题/检索提示，分区有紧凑着色标题（不是满屏横线），键帽与说明两端对齐、说明弱化，长说明折叠成更短的第一行 + 续行缩进；并支持按分区首字母或上下快速跳转。

## What Changes

- 重排 TUI 帮助页（`internal/ui/help.go`、`keymap.go`）：
  - 分区标题改为紧凑着色标签（`▍navigation` 或 `› navigation` 风格），右侧不再画满宽横线，顶部保留分区数量/键数信息；
  - 键列仍按 `helpKeyWidth` 对齐，键用 bold accent，说明用 body；续行保持缩进对齐；
  - 帮助页顶部分区指南（一行列出全部分区名，如 `navigation · tree · diff · ...`），配合 `/ ` 搜索与 `tab`/`shift+tab` 在分区间跳转（首尾循环）；
  - 空查询时在最后加一行提示 `/ search · tab sections · esc close`；
  - 保持 `diffwalk help keys`（`KeymapUsageTextAt`）单行文本格式不变，使 `--help` 与 README 键表继续同步；
- 加入分区跳转键 `tab` / `shift+tab`（帮助 overlay 专用，不改其他页面键位），并在 keymap 的 `help` 分区记录 `help-section`；
- 调整现有帮助页测试（`──` 标题断言、行数断言、README 键表同步）；
- 更新 README 的帮助页描述与 spec（`terminal-ui` 帮助 overlay 需求）。

## Impact

仅 TUI 帮助 overlay 的呈现与导航；CLI `--help` / `help keys` / README 键表输出不变；TUI 其他页面键位不变。
