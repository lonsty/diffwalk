# Design

## 决策

- 参考：k9s `?`（色块标签分区、顶部帮助提示）、lazygit `?`（左右键列对齐 + 弱化描述、可滚动）、tig `?`（紧凑分区标题）、`less`/`bat` 帮助在顶部给出打开/关闭/搜索提示。
- 分区标题：改用紧凑的 ` ▸ navigation`（bold accent，无满宽横线）；在 60 列以下也不溢出。保留一个 `` 空行区隔。
- 顶部指南行：渲染在帮助正文第一行（可被搜索过滤掉：搜索时只在正文显示匹配分区，指南行只在空查询时显示，避免搜索时干扰），格式 ` sections: navigation · tree · repo picker · ref picker · diff · comment editor · comments · claude sessions · help · mouse · repo status`。
- 分区跳转：帮助页处理 `tab`（下一分区）/ `shift+tab`（上一分区），计算目标分区标题在行列表中的偏移并设置 `helpOff`（若目标已在视口内则不滚动）。需要把每个分区的首行索引记在缓存里。
- 底部提示：空查询时帮助页 Hint 已经显示 `/ search ↑↓ scroll esc close`；补充 `tab sections`（当有多个分区时）。避免用新的 keymap 条目破坏 hint_builder_test 的字节稳定性：Hint 仍用 `hintGroupItems` 拼 hint("help-search")/hint("help-scroll")/hint("help-close") 以及新增 hint("help-sections")（在 keymap 的 help 分区加条目 `help-sections`：Keys "tab shift+tab"，HintKey "tab"，Short "sections"，Long "jump to the next / previous section"，Usage false 以避免改变 --help 键表）。
- `helpLines()` 缓存：`helpLineCache` 增加 `secOffsets []int`（每个分区标题在渲染后行列表中的行号）以及 `guideLine` 等派生数据，避免每帧扫描。

## 边界

- 不改 `KeymapUsageTextAt` 输出（`--help` 与 README 键表测试依赖）。
- 不改其他页面键位、不改 diff/comment 等页面逻辑。
- 帮助搜索保持现有 `space-separated AND / !term` 语义。

## 实现后补充

- 帮助分区标题为 ` ▸ <name>`（bold accent，不画横线）；空查询正文顶部为单行 `sections:` 指南（短标签 navigation/tree/repo/refs/diff/editor/comments/claude/help/mouse/status，用 ` · ` 连接，按宽度裁剪不溢出）；搜索时指南行隐藏。
- `help-sections` keymap 条目（Usage false）提供 `tab`/`shift+tab` 跳转；`jumpHelpSection` 把超过 `maxOff` 的分区标题钳到 maxOff，前向找第一个 `> cur` 的标题、后向找第一个 `< cur` 的标题，找不到时分别回绕到首个标题/底部；底部提示在可滚动时显示 `/ search ↑↓ scroll tab sections esc close`。
- code review 修正：tab 循环在钳制后不再卡死（回归测试 `TestHelpTabCyclesThroughAllSections`）；指南行改为单行裁剪（短标签），窄宽度（2/5/10/12/20）不溢出；清理死代码与过时注释。
