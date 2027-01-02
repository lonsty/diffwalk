# Spec Delta

## ADDED Requirements

### Requirement: help keys 速查页标题与目录
`diffwalk help keys` 输出 SHALL 以单行标题 `diffwalk keys — full TUI key reference` 开头，空一行后给出分区目录 `sections: navigation · tree · repo picker · ref picker · diff · comment editor · comments · claude sessions · help · mouse`（逻辑上为一行，顺序与 TUI `?` 帮助页的 sections guide 一致），随后空一行输出大写标题 `KEYS`，再展开各 `  <section>:` 小节与键位条目。目录行 MUST 在宽度不足时按既有 wrap 规则换行且不丢失小节名；plain 输出 MUST 无颜色转义；彩色终端下标题行加粗、`KEYS` 与 section 标题加粗青色、键列加粗青色、说明保持默认色、缩进 notes 弱化，且所有行可见宽度与 plain 输出一致；keymap 条目内容、顺序与 `--help`、`help <command>` 的既有行为 MUST 不变。

#### Scenario: help keys 头部与目录
- **WHEN** 用户运行 `diffwalk help keys`
- **THEN** 输出首行为 `diffwalk keys — full TUI key reference`，其后空一行是以 `sections: ` 开头、包含 navigation 到 mouse 全部小节名（` · ` 分隔）的目录，再空一行是 `KEYS`，之后是 `  navigation:`、`  tree:` 等小节

#### Scenario: 彩色终端样式
- **WHEN** 输出为彩色终端（非 NO_COLOR、非 dumb）
- **THEN** 标题行加粗、`KEYS` 与每个 `  <section>:` 标题加粗青色、键列加粗青色、notes 弱化，去除 ANSI 后与 plain 输出逐字一致

#### Scenario: 窄宽度与脚本输出
- **WHEN** 终端/管道宽度为 50 或重定向到文件
- **THEN** 目录行换行但不丢任何小节名，所有行不超过宽度，输出不含 ANSI 转义

#### Scenario: 既有行为不变
- **WHEN** 用户运行 `diffwalk --help`、`diffwalk help comment list` 或查看 TUI `?` 帮助页
- **THEN** 内容与布局不变；`--help` 仍提示 `diffwalk help keys` 查看全部键位
