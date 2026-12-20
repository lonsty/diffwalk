## MODIFIED Requirements

### Requirement: 预挂载预览卡与模式提示
outdated 评论处理模式进入预挂载后 MUST 隐藏底部信息卡，并在预挂载目标代码行下方显示虚线边框预览卡；预览卡 MUST 显示当前评论 ID、原行标签（`was new N`/`was old N`）、原代码引用行与评论正文，样式沿用评论卡片配色但边框为虚线；原代码引用 MUST 使用 Markdown 引用块格式（`> <quote>`）。预挂载按逻辑行锚点记录，并排布局续行与首行等价。预挂载状态下状态栏 MUST 提示 `Enter` 确认挂载与 `Esc` 取消预挂载，diff 页页脚键位提示 MUST 切换为 `⏎ attach`、`esc cancel`；普通模式（非预挂载）状态栏页脚 MUST 在键帽提示之后以暗色文本提示单击预挂载（`click pre-attach`）与双击一步挂载（`double-click attach`）；已解决评论 MUST NOT 显示预览卡。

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
- **THEN** 状态栏页脚在键帽提示之后以暗色文本显示 `click pre-attach · double-click attach`
