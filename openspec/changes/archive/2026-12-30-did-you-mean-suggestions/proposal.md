# Proposal

## Why

CLI 里输入错误的子命令或 flag 时，报错只给一句话（`unknown subcommand "lis"` / `unknown flag --jason` / `unknown topic "commnet"`），用户要自己对照 `--help` 列表找拼写。成熟 CLI 工具普遍提供 `did you mean` 建议：
- git：`git statu` → `git: 'statu' is not a git command. See 'git --help'.` 并在类似场景提示候选词；
- cargo/clap（`error: unexpected argument '--jason' found ... tip: a similar argument exists: '--json'`）；
- gh、kubectl、npm 等均在未知子命令/选项时报出最近似候选。

## What Changes

- 新增共享的编辑距离建议器（`cmd/diffwalk/suggest.go`）：
  - `suggestNearest(input string, candidates []string, max int) []string`：按 Damerau-Levenshtein 距离 + 前缀/包含加权，返回距离不超过阈值（短词 1、长词 2）的最佳候选，最多 3 个；
  - 无近似候选时返回空，不产生噪声。
- 所有未知子命令报错追加 ` (did you mean <candidate>?)` / 多个候选用 ` or `：
  - 顶层疑似未知命令（`diffwalk lis` 之类）在 TUI 参数解析前给出未知命令错误？现有顶层参数是 base-ref/head-ref，不当作子命令；保留现状，仅对已知组内子命令生效：
  - `comment` / `mark` / `bookmark` / `ignore` / `config` / `help` 的未知子命令；
  - `help <group> <sub>` 未知子命令。
- 未知 flag 报错（`parseFlagsMulti`）追加 ` (did you mean --json?)`，候选来自该命令已注册的 value/bool/multi flags；
- `diffwalk help <topic>` 的未知 topic 同样给出最近似 topic（含 comment 子命令、keys、version）。
- 建议只附加在错误文本行（stderr），不改变退出码（2）与 usage 文本。
- 补测试（近似拼写、无匹配不提示、多候选、组内各命令与 flag 场景）与 README/spec。

## Impact

仅错误信息文案增强，退出码、用法输出、JSON 输出不变。
