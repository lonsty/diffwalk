# Design

## 决策

- 参考：k9s help overlay 顶部的 sections guide、less `h` 的标题首行、lazygit 帮助页的标题/分区、以及本仓库 TUI `?` 帮助页已有的 `helpSectionGuide()`（`sections: navigation · tree · …`）。CLI 版 `help keys` 与 TUI 版共用 `helpSections` 顺序，避免两套名字。
- 头部三行：
  1. `diffwalk keys — full TUI key reference`（`—` 标题行会被 `colorizeUsage`/`colorizeKeymapUsage` 识别为加粗标题）；
  2. 空行；
  3. `sections: …`（与 TUI 同一顺序，单行；超出宽度时按现有 wrapping 规则换行，目录本身不裁剪到丢失名字）。
- 明细大标题 `KEYS` 与 `colorizeKeymapUsage` 的 `[A-Z][A-Z0-9 -]+` 标题规则一致：加粗青色。
- `colorizeKeymapUsage` 增加识别 `diffwalk ... — ...` 的首行标题（加粗），其余规则保持不变（`KEYS` 与 `  section:` 加粗青色，键列加粗青色，缩进 notes 弱化）。
- `KeymapUsageTextAt(width)` 是唯一渲染入口，`--help keys`、`help keys` 与测试都从它生成，保证路径一致。

## 边界

- 不改 keymap 表条目、顺序、描述、notes。
- 不改 TUI `?` 帮助页布局（它已有 sections guide）。
- 不改 `--help` 顶层、`help <command>`、`help keys` 的退出码/错误行为。
- 保持 plain 输出可被脚本 grep（头部为普通文本，无 ANSI）。
