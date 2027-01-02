# Proposal

## Why

`diffwalk --help` 顶层的 COMMANDS/OPTIONS 已有结构，但 `diffwalk help keys` 目前只以 `keys:` + 10 个英文小节标题（navigation/tree/repo picker/…）直接堆叠整份 keymap，既没有一句话说明这份文档是什么，也没有小节索引，读者无法先看清有哪些分区再跳读；`--help` 说明里也只写了 “help keys”，而 `diffwalk help -h` 的 usage 才有 `diffwalk help [COMMAND...]`。成熟 CLI/TUI 的速查页（k9s help 顶部 sections guide、less `h` 首行摘要、gh/npm 的 `help --help` 指引、lazygit 帮助标题栏）都会先给文档标题与分区目录，再展开明细。

此外 `help keys` 的 `keys:` 标题和小节标题与普通 usage 的 `SECTION` 大写标题风格不一致，颜色区分也不够：小节标题和小节名在视觉上难以一眼分辨。

## What Changes

- `diffwalk help keys` 输出顶部新增标题行与目录行：
  - 标题行 `diffwalk keys — full TUI key reference`（复用 usage 的 `—` 标题样式）；
  - 目录行 `sections: navigation · tree · repo picker · ref picker · diff · comment editor · comments · claude sessions · help · mouse`（与 TUI `?` 帮助页的 sections guide 同一顺序，保持单行并在宽度不足时按现有 wrap 规则换行）；
  - 明细大标题由 `keys:` 改为 `KEYS`（与 usage 的 `USAGE`/`OPTIONS` 同风格），小节标题保持 `  <section>:` 缩进格式。
- 相应更新 `colorizeKeymapUsage`：标题行加粗，`KEYS` 与 section 标题加粗青色，键列加粗青色，说明保持默认，notes 弱化；可见文本不变。
- 测试更新：`help_test.go`、`usage_color_test.go`、`usage_format_test.go`、`internal/ui/help_presentation_test.go` 的开头断言改为适配新头部（仍校验 `  tree:`、`  diff:` 与宽度）。
- README 与 `cli-help` spec 同步说明 `help keys` 的新头部与目录行。

## Impact

仅 `diffwalk help keys` 的展示（标题/目录/大标题配色）与说明文字；keymap 表本身、各小节条目、TUI `?` 帮助页、`--help` 顶层内容、`help <command>` 行为均不变。
