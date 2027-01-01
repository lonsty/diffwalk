# Design

## TUI 帮助页（internal/ui）

- `keymap.go`：
  - 新增 `m.helpSectionHeader(sec string) string`：前导 1 空格 + 加粗 Accent 的
    `── <sec>` + 1 空格 + 以 `m.theme.Rule` 渲染的 `─` 规则线，行宽不超过
    `m.width`（窄终端放不下时不填规则线）。替换 `" " + badge(m.theme, sec)`。
    `badge()` 保留（无其他调用时可删）。
  - `helpRow` 键位列加粗：`"   "` + `\033[1m` + `addColoredPadded(Accent, k, pad)`
    + `\033[22m` + 说明（Body）。`helpRowStyled(k, d, descColor, query)` 在
    query 非空时对说明用 `queryMatchSpans` + `writeMatchText`（命中加粗 Accent）。
  - `helpWrappedRowsStyled(k, text, w, color, query)`；`helpEntryRows` 保持说明
    用 Body（query 为空），新增 `helpEntryRowsQuery(k, d, notes, query)`：主说明
    Body + query 高亮，`notes` 用 Dim + query 高亮。续行沿用说明列对齐与缩进。
  - `helpKeymapLinesFor(query)`：命中条目用 `helpEntryRowsQuery`；分区之间插入
    空行（第一分区前不插）；分区标题用 `m.helpSectionHeader(sec)`。
  - `KeymapUsageTextWidth(width int) string`：--help 键位块按宽度换行，首行
    `"    " + fill(Keys, keyWidth-1) + " " + Long`，续行缩进 `4 + keyWidth` 列并
    按词换行（超长词硬断）；`KeymapUsageText()` 以宽度 100 调用。
- `help.go`：
  - `computeHelpLinesDisplay`：键位表与 repo status 图例之间插入空行（两者都非空时）。
  - `repoStatusLegendFor(query)` 使用 `helpEntryRowsQuery` 与 `helpSectionHeader`；
    抽出 `repoStatusLegendRows` 供计数与渲染共用。
  - 新增 `helpMatchCounts() (matched, total int)`：按与搜索相同的 matcher 统计键位
    表条目（含 HelpSec 的）与 repo status 图例行。
  - `helpNoMatchLines` 不变。
- `pagespec.go`：`helpPage` 的 `TitleSegs` 返回 `help` + 统计段
  （无查询 `N keys`，有查询 `M/N keys`）；`Tail` 在 `helpSearching` 时查询后
  加 `_` 光标。`helpLineCache` 键含 query/width/theme 已足够。

## CLI help 格式化（cmd/diffwalk）

- 新增 `usage_format.go`：
  - `usageDefaultWidth = 100`，`usageWidth()` 读 `COLUMNS`（正整数，夹在 60–120）。
  - `usageText(raw string) string` = `formatUsage(raw, usageWidth())`。
  - `formatUsage(text, width)` 逐行处理：显示宽度不超过 width 的行原样保留；超宽行：
    - 缩进两空格且以 `diffwalk ` 开头的 synopsis：按顶层 `[...]` 选项组切分 token，
      在组间断行，首行前缀原缩进，续行 4 空格缩进；单个组超宽才硬断。
    - 定义行（`^ {2,}键\s{2,}说明$` 且键列不超过 width/2）：按词换行说明，续行对齐
      说明起始列。
    - 其余（段落/通用缩进行）：按词换行，续行沿用前导缩进。
    - 空白行保留；不截断任何文本。
  - `topUsageText(width int) string`（main.go）：`formatUsage(usageHead, width)` +
    `ui.KeymapUsageTextWidth(width)` + `"\n"` + `formatUsage(usageTail, width)`。
- 将 `comment.go`、`comment_review.go`、`comment_send.go`、`mark.go`、
  `ignore.go`、`completion.go`、`config_cli.go`、`doctor.go`、`stats.go` 中
  所有打印 usage 常量的位置改为 `usageText(<usage>)`（含错误信息中的 `%s`）。
- README：更新帮助页说明段落（层级/空行/高亮/计数/光标），并在 Usage 处说明
  `--help` 按 `COLUMNS`（缺省 100）换行。

## 测试

- `internal/ui/help_presentation_test.go`：分区标题规则线与空行、键位加粗/备注 Dim、
  搜索高亮、标题计数、搜索输入态光标、`KeymapUsageTextWidth` 在 80/120 列下换行且
  完整保留说明、续行对齐说明列。
- `cmd/diffwalk/usage_format_test.go`：synopsis 选项组不拆、续行 4 空格、定义行对齐、
  COLUMNS 夹紧与缺省、所有 usage 常量在 80 列下无超宽行、顶层 `topUsageText` 键位
  块换行。
- 更新既有测试：`help_row_builder_test.go`（参考行加粗）、`help_search_lower_test.go`
  与 `help_sections_index_test.go`（参考实现含空行/标题/高亮）、
  `help_search_test.go`（--help 单行改为宽度 120 单行 + 80 列换行断言）、
  `filter_multi_term_misc_test.go`（raw joined 改 stripANSI）、
  `tree_outdated_filter_test.go`（usage 短语按空白归一化匹配）。
