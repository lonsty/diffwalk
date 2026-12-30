# Spec Delta

## ADDED Requirements

### Requirement: diff 页长行水平滚动
diff 页 SHALL 支持对超出视口宽度的代码行水平滚动：`Shift+→` 向右滚动 8 列、`Shift+←` 向左滚动 8 列，偏移 MUST 夹紧在 `[0, max(0, 最长可见行宽 - 视口宽)]`；滚动只作用于代码行，注释卡片、行内编辑器与预挂载卡片 MUST 保持完整显示不被左截。加载或重新渲染文件（`applyDiffLoaded`）、打开另一个文件、整文件/换行视图切换、切换布局、切换忽略空白、重新加载与关闭 diff MUST 把偏移归零，同一文件内移动光标 MUST 保留偏移。当前文件所有可见行都不超过视口宽度时按 `Shift+→` MUST 为 no-op 并在状态栏提示 `no long lines to scroll`。偏移大于 0 时 diff 页脚 MUST 显示当前列偏移（`col N`）。键位单一来源表 MUST 新增 `diff-scroll-left` / `diff-scroll-right` 条目并同步到帮助页、`--help` 与 README。

#### Scenario: 长行滚动看到后半段
- **WHEN** 当前文件有一行宽于终端宽度，用户在 diff 页按 `Shift+→`
- **THEN** 代码行左移 8 列，视口内可见行尾文本；页脚显示 `col 8`；按 `Shift+←` 回到 `col 0`

#### Scenario: 偏移夹紧与短行 no-op
- **WHEN** 偏移已到达最大可滚动列时继续按 `Shift+→`，或在所有行都短于视口的文件上按 `Shift+→`
- **THEN** 前者停在最大偏移不越界；后者偏移保持 0 并提示 `no long lines to scroll`

#### Scenario: 卡片与编辑器不随水平偏移裁剪
- **WHEN** 偏移大于 0 时文件中有打开的注释卡片或行内编辑器
- **THEN** 卡片与编辑器的文本从行首完整显示，不被左侧裁掉

### Requirement: diff 水平滚动状态重置与文档同步
切换文件、重新加载、切换整文件/hunk、布局或忽略空白时水平偏移 MUST 归零；帮助页、`--help` 与 README 键位块 MUST 经单一来源表包含 `Shift+←`/`Shift+→` 水平滚动条目，README diff 说明段落 MUST 描述水平滚动行为。

#### Scenario: 切换文件后偏移归零
- **WHEN** 在文件 A 中向右滚动后按 `J` 切换到文件 B 或按 `r` 重新加载
- **THEN** 新文件的水平偏移为 0，不沿用旧偏移
