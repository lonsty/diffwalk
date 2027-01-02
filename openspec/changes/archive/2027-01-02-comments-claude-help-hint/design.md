# Design

## 决策

- 与既有 `tree-help`/`repo-help`/`diff-help` 完全同构：同一 keymap 表项结构（无 HelpSec/ReadmeSec/Ctx 绑定，因为 `?` 由全局 handleKey 处理，不进帮助页/README 键表与 `--help`）。
- 放在各页 hint 的倒数第二项（`esc back`/`esc cancel` 之前），保持“help 在末尾、back 最后”的阅读顺序与树页/diff 页一致。
- 不改 hint 溢出裁剪机制（footerLineModeColored 已有）。

## 边界

- 不改 `?` 的行为、帮助覆盖层内容、帮助键表（Usage: false 不进入 `--help`）。
- 不改评论总览/Claude 会话页其它 hint 的文案、顺序与键位。
- 窄终端下原有 hint 裁剪逻辑不变。
