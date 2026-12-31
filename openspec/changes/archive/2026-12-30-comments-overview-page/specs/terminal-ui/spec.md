# Spec Delta

## ADDED Requirements

### Requirement: 评论总览页列出当前范围全部评论

树页 MUST 提供 `C` 键（单一来源 keymap 条目 `tree-comments`，`ctxTree`，帮助页与 README 同步；`c` 已用于 `tree-compare`）打开评论总览页；该页 MUST 按 path、行号、创建时间、id 升序列出当前范围（`rangeKey()` 对应 scope）的全部评论线程（含 open/resolved/outdated），每行显示 `path:line`、三类型状态、根作者、根消息摘要与消息数，状态着色与现有主题一致；无评论时居中显示 `no comments`；`Esc`/`q` MUST 返回树页（有保留过滤时先清过滤）；页面 MUST 使用统一页面框架（标题含评论计数、右侧 ref chips 可点击、页脚提示与 `cursor/total · rows a-b` 尾段、`?` 打开帮助）。

#### Scenario: 打开总览页并列出评论
- **WHEN** 当前范围有两个文件的评论（含一条 resolved），用户在树页按 `C`
- **THEN** 页面标题含评论数，正文按路径顺序列出所有评论，resolved 行带 resolved 状态，退出码/页面正常渲染

#### Scenario: 空范围
- **WHEN** 当前范围没有任何评论，用户按 `C`
- **THEN** 正文居中显示 `no comments`，按 `Esc` 返回树页

#### Scenario: 返回树页
- **WHEN** 用户按 `Esc` 或 `q` 从总览页返回
- **THEN** 回到树页且光标仍在原文件行

### Requirement: 评论总览页导航、过滤与匹配高亮

总览页 MUST 支持 `↑↓/jk` 移动、`Ctrl+D/PgDn` 与 `Ctrl+U/PgUp` 半页、`g/G` 首尾、滚轮滚动与鼠标单击选中/双击跳转/悬停高亮；`/` MUST 进入过滤输入（可过滤 path、根消息正文与作者，大小写不敏感子串；行内编辑键复用共享编辑逻辑，`Enter` 保留查询并退出输入，`Esc` 清空并恢复过滤前光标），过滤时标题附 `X of Y`、页脚徽标显示 `filter <query>`、无匹配居中显示 `no comments match "<q>"`，匹配字符在路径与摘要中高亮且行宽仍严格等于终端宽度。

#### Scenario: 过滤与高亮
- **WHEN** 总览页有 3 条评论，用户按 `/` 输入 `fix` 后回车
- **THEN** 仅显示匹配 `fix` 的评论行，标题显示 `1 of 3`，徽标显示 `filter fix`，匹配字符高亮且渲染行宽不变

#### Scenario: 无匹配与清空
- **WHEN** 过滤输入 `zzz` 按 Enter，再按 `/` 后按 Esc
- **THEN** 无匹配时居中显示 `no comments match "zzz"`；Esc 清空过滤并恢复全部评论与原光标行

#### Scenario: 鼠标操作
- **WHEN** 用户单击某行、双击同一行、或滚动滚轮
- **THEN** 单击选中该行，双击跳转到该评论 diff，滚轮只移动视口不移动光标

### Requirement: 评论总览页跳转与行内操作

总览页按 `Enter` MUST 打开该评论所在文件的 diff 并把光标定位到锚定行（new 侧优先、否则 old 侧，落地时展开该评论的折叠状态并滚动到可见）；文件已不在变更集时 MUST 给出 notice 并留在总览页；锚点行不可见时 MUST 落到文件首行并在状态栏提示。`x` MUST 切换该评论 resolved/reopened 并即时刷新行状态与树/计数（与 diff 页 `x` 同一存储路径）；`d` MUST 进入二次确认（`confirmDeleteComment`，确认键 `d`，其他键取消），确认后删除该评论并刷新列表与树；`y` MUST 复用导出逻辑，`Y` MUST 打开 Claude 会话选择器。

#### Scenario: Enter 跳转到锚定行
- **WHEN** 总览页选中一条锚定在 `a.txt` 新侧第 2 行的评论并按 `Enter`
- **THEN** 打开 `a.txt` 的 diff 且光标位于该行，该评论保持展开

#### Scenario: 文件已不在变更集
- **WHEN** 评论所在文件已被移出当前范围，用户按 `Enter`
- **THEN** 状态栏提示该文件不在变更集中，页面仍停留在总览页

#### Scenario: 解决与删除
- **WHEN** 总览页选中 open 评论按 `x`，再选中另一条按 `d` 后再按 `d`
- **THEN** 前者变为 resolved 且行状态刷新；后者在第一次 `d` 时只显示确认提示不删除，第二次 `d` 后该评论从列表与存储中移除
