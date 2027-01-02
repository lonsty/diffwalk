# Design

## 决策

- 参考：`gh issue --help`（子命令列表 + 一行摘要 + 共享 flags）、`git commit --help`（USAGE + OPTIONS 定义表）、
  `cargo build --help`（`Options:` 逐项定义）、`kubectl -h`（同级别子命令可用动词表）。
- 新增 `cmd/diffwalk/usage_doc.go`：
  - `type usageDoc struct { Title, Usage []string, Sections []usageSection }`，section 是 `{Heading string; Lines []string}`；
  - `render()` 输出：标题行、空行、`USAGE`、缩进两格的用法行、各 section（标题 + 行）、尾空行；再交给 `formatUsage`。
  - 定义行沿用现有 `--flag VALUE   description` / 大写键约定，`formatUsage` 已支持对齐续行。
- `comment` 的 291 行散文拆成：
  - 组总览（`commentGroupUsage`）：USAGE 列出全部子命令形态；COMMANDS 一行摘要；FILTERS 公共筛选 flag；WRITE COMMANDS 约定；JSON/JSONL 与只读约定。
  - 每个子命令 `commentSubUsage[sub]`（`usageDoc`）：USAGE 行（保留旧 synopsis 的选项组，便于按组折行）、OPTIONS 定义表（逐 flag 一行）、`NOTES`（原散文按子命令归档，保留干跑/--stdin/退出码/文本输出格式等全部句子）。
  - `commentCLI.run` 与各子命令解析到 `help` 时输出对应子命令的 usage；未知子命令错误附组总览。
- 子命令帮助定位：`diffwalk comment list --help` → list 的 `usageDoc`；`diffwalk comment --help` → 组总览。
- 其它组（mark/bookmark/stats/ignore/config/doctor/completion）：保留旧说明文本，改成 `usageDoc` 结构（USAGE 行 + COMMANDS/OPTIONS/NOTES），不丢失语义。
- `helpCLI` 支持 `help <group> <sub>` 分派到子命令 usage（通过 `helpSubUsage(group, sub)` 回调表）；`help <group>` 输出组总览。
- 现有测试调整：`TestSubcommandHelpFlag` 对子命令 `--help` 的断言从“组 usage 前缀”改为“usage: 前缀 + 命令名”；`TestHelpSubcommandTopics` 对子命令 topic 的期望改为子命令 usage；`usage_format_test` 的常量清单更新。

## 边界

- 不改变任何命令行为与输出格式；组总览与子命令帮助全部从 `usageDoc` 生成以保证结构一致。
- 配色（后续补充，用户反馈帮助段无分段无颜色）：仅终端输出启用 `usage_color.go` 的两色层级（参考 clap/gh）：标题加粗、分区标题与定义键列加粗青色、synopsis 命令词加粗、正文默认色；`help keys` 标题/键列加粗青色、注释 dim。非终端/`NO_COLOR`/Ascii 保持纯文本。

## 实现后补充

- `usageDoc` 在 `usage_doc.go`：`Title`、`Usage[]`、`Sections[]{Heading,Lines}` 渲染为标题行 + `USAGE` + 各段，交给 `formatUsage`；`usageDef/usageCommand/usageNotes/legacyGroupDoc` 为辅助构建函数。
- `comment` 全部 15 个子命令的帮助在 `comment_help.go` 的 `commentSubDoc(sub)` 与 `commentGroupDoc()`：组总览 USAGE/COMMANDS/OPTIONS/WRITE COMMANDS/READ-ONLY；子命令 USAGE/OPTIONS/NOTES。`commentUsage = commentGroupDoc().render()`，各子命令解析 `pf.bools["help"]` 时输出 `commentSubText(sub)`（resolve/reopen 共用函数按 resolved 布尔取 sub 名）。
- `mark/bookmark/ignore/config/stats/doctor/completion` 通过 `legacyGroupDoc` 由旧常量生成分区结构（原常量改名 `legacyXxxUsage`），保留全部说明文字，COMMANDS 一行摘要由各自 summaries 表生成。
- `formatUsage` 的 `hasUsageOptionGroup` 收紧为只认 `[--`（真正的选项组），避免说明中的字面量 `[...]` 被误判为 synopsis 而拆行。
- `helpCLI` 的 `helpGroupUsage` 改为 `helpGroup` 结构，comment 有 `subHelp` 解析器，`help comment list` 与 `diffwalk comment list --help` 输出一致。
- 测试调整：`TestSubcommandHelpFlag` 断言子命令帮助含 `USAGE\n  diffwalk comment <sub>`；`TestSubcommandHelpTextMatchesGroup` 改为验证子命令帮助只含自身文档；新增 `help_sections_test.go`（组帮助结构、子命令帮助不泄漏其他子命令、`help comment <sub>` 一致）。
- 实现后补充（配色与排版）：新增 `usage_color.go`（`usageTextFor`/`usageColorizePlain`/`usageColorizeKeymap`/`colorizeUsage`/`colorizeKeymapUsage`），所有 help 输出经 `usageTextFor`/`usageDocTextFor`/`commentSubTextFor`/`usageTopTextFor` 在字符设备终端自动着色，ANSI 不改变显示宽度（去 SGR 后与纯文本逐字节相同）；`help keys` 用 `ui.KeymapUsageDescCol()` 对键列着色；`help help` 改为 `usageDoc`；`comment` 组 WRITE COMMANDS/READ-ONLY 段落改为 `usageNotes`；`isUsageDefinitionLine` 只把全大写环境键或 `$` 路径当键列，避免行首普通单词被误染。测试见 `usage_color_test.go`。
- 实现后补充（补齐非 comment 组子命令帮助）：新增 `usage_subdoc.go`（`legacySubDoc`/`legacySubDocText`/`usageSentencesForSub` 等），从各组 legacy 文本派生子命令文档：USAGE 仅保留该子命令形态，NOTES 取该子命令段落与共享上下文段，末尾一行指向组总览；`markSubDoc`/`bookmarkSubDoc`/`ignoreSubDoc`/`configSubDoc`/`completionSubDoc` 接入各子命令 `--help` 与 `help <group> <sub>`（`helpGroup.subHelp` 由 `genericSubHelp` 包装）。
- 配色修正（code review）：`colorizeKeymapUsage` 按显示宽度切键列（多字节键位 `shift+↓ shift+↑` 完整着色）；定义行/键列识别要求两空格描述间隙，普通散文续行不再被误染；`TERM=dumb`/空或 Ascii profile 时保持纯文本，不因 `CLICOLOR_FORCE` 强制上色；`comment list/sessions/scopes --json` 描述改为 JSON 数组形态；`WRITE COMMANDS` 去掉 `send` 的 `--as`；`scopes` NOTES 补充 `--prune` 互斥项；`comment` 组 READ-ONLY 段不再重复 `show` 的 scope 推导说法。
