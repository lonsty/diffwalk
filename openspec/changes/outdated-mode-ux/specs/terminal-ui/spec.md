# Spec Delta

## MODIFIED Requirements

### Requirement: outdated 评论处理模式信息卡
outdated 评论处理模式（`m`）非预挂载时，diff 视图正文底部 MUST 固定显示当前评论的信息卡，不随代码滚动；信息卡 MUST 显示评论 ID、当前序号 `i/n`、原行标签（`was new N` 或 `was old N`）、原代码引用行与评论正文，并沿用评论卡片配色与边框；原代码引用 MUST 以 Markdown 引用块格式（`> <quote>`，暗色引用样式）显示，而不是 `orig:` 前缀。已解决（resolved）评论的信息卡 MUST 沿用现有已解决样式（绿色 `✓ resolved` 标记 + 暗色行号标签，卡片配色不变），与 active 已解决评论一致。信息卡高度 MUST 被限制以保证代码区至少保留 3 行可见。

#### Scenario: 底部信息卡显示当前评论上下文
- **WHEN** 用户按 `m` 进入模式
- **THEN** diff 视图底部显示信息卡，呈现评论 ID、序号、原行标签、原代码引用与正文

#### Scenario: 原行标签与引用
- **WHEN** 当前评论原锚点在 new 侧第 12 行、原代码为 `TWO`
- **THEN** 信息卡显示 `was new 12`，原代码引用以 `> TWO` 的引用块格式显示（暗色），不出现 `orig:` 前缀

#### Scenario: 已解决评论沿用已解决样式
- **WHEN** 当前评论已标记为 resolved 且处于模式循环中
- **THEN** 信息卡标题显示绿色 `✓ resolved` 与暗色行号标签，卡片配色与其他评论一致，与 active 已解决评论样式一致

#### Scenario: 滚动时信息卡固定
- **WHEN** 模式中用户移动光标或滚动代码
- **THEN** 代码在信息卡上方的视口内滚动，信息卡固定在正文底部

#### Scenario: 小终端保留代码行
- **WHEN** 终端正文高度很小而信息卡内容需要多行换行
- **THEN** 信息卡高度被裁到上限，代码区仍至少保留 3 行

### Requirement: 预挂载预览卡与模式提示
outdated 评论处理模式进入预挂载后 MUST 隐藏底部信息卡，并在预挂载目标代码行下方显示虚线边框预览卡；预览卡 MUST 显示当前评论 ID、原行标签（`was new N`/`was old N`）、原代码引用行与评论正文，样式沿用评论卡片配色但边框为虚线；原代码引用 MUST 使用 Markdown 引用块格式（`> <quote>`）。预挂载按逻辑行锚点记录，并排布局续行与首行等价。预挂载状态下状态栏 MUST 提示 `Enter` 确认挂载与 `Esc` 取消预挂载，diff 页页脚键位提示 MUST 切换为 `⏎ attach`、`esc cancel`；普通模式状态栏须提示单击预挂载与双击一步挂载；已解决评论 MUST NOT 显示预览卡。

#### Scenario: 预览卡出现在目标行下方
- **WHEN** 用户单击一个可评论行进入预挂载
- **THEN** 底部信息卡消失，该行下方显示虚线边框预览卡，显示 ID、原行标签、`> ` 格式的原代码引用与正文

#### Scenario: 预览卡随滚动移动
- **WHEN** 预挂载状态下用户用滚轮滚动 diff
- **THEN** 预览卡随目标代码行一起滚动，信息卡保持隐藏

#### Scenario: 并排续行点击等价
- **WHEN** 在并排布局下用户单击某个代码行折行后的续行
- **THEN** 预挂载目标解析为该逻辑行锚点，预览卡显示在该逻辑行组之后

#### Scenario: 预挂载状态栏
- **WHEN** 用户单击可评论行进入预挂载
- **THEN** 状态栏提示 `Enter attach` 与 `Esc cancel pre-attach`，页脚显示 `⏎ attach` 与 `esc cancel`

#### Scenario: 模式中鼠标提示
- **WHEN** 用户进入模式但尚未预挂载
- **THEN** 状态栏提示中有单击预挂载与双击一步挂载说明
