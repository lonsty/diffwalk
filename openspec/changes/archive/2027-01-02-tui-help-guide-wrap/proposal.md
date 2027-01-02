# Proposal

## Why

TUI 的 `?` 帮助页顶部 `sections:` 指南行使用短标签但整行用 `trimWidth` 硬裁：在 100 列默认终端上只显示到 `… · claude`，`help · mouse · status` 三个分区从目录里消失，读者以为帮助只有前几个分区；在 80 列及更窄终端上丢得更多。同类的 CLI `diffwalk help keys` 已改为按宽度换行且不丢小节名（k9s / less 指南行 + 现代 CLI wrap 约定），TUI 指南行仍停留在裁剪。

## What Changes

- `helpSectionGuide()` 改为按终端宽度换行：保留 `sections: ` 前缀，后续行缩进对齐（与 `help keys` 的换行一致），所有分区短标签（navigation · tree · repo · refs · diff · editor · comments · claude · help · mouse · status）任何宽度下都不被丢弃；`sections: ` 用 Dim 色、分区名用 Body 色。
- 其余帮助页行为（分区标题、tab/shift+tab 跳转、搜索隐藏指南行、help keys 头部）保持不变。
- 测试：`TestHelpSectionGuideAndJump`、`TestHelpTabCyclesThroughAllSections` 改为断言换行后不丢分区名与行宽不超限；补窄宽度（20 列）换行测试。
- README 与 `terminal-ui` spec 同步说明指南行会换行。

## Impact

仅 TUI `?` 帮助页顶部指南行的展示（由裁剪改为换行）；keymap 条目、帮助内容、键位、CLI 帮助输出不变。
