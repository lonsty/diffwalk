# Spec Delta

## ADDED Requirements

### Requirement: Claude 会话选择器支持 / 过滤

Claude 会话选择器（`Y` 打开）MUST 接受 `/` 进入过滤输入：键入可打印字符按大小写不敏感子串匹配会话的显示名（无名称时为 session id 前缀）、工作目录 CWD（原始路径或展示用 `~` 形式）或完整 SessionID，`Enter` 保留过滤、`Backspace` 删除最后一个 rune、`Esc` 清空过滤、退出输入并恢复过滤前选中的会话；过滤输入激活时页面快捷键（`r` 重扫、`Enter` 发送、`q` 退出等）MUST NOT 触发。过滤只影响展示与发送目标选择，不改变 `claude.Sessions` 的发现与排序规则；上下移动、`g`/`G`、鼠标点击/悬停、页脚尾行计数、标题会话数与发送目标 MUST 基于过滤后的可见会话列表；保留过滤时再次按 `Esc`/`q` MUST 先清空过滤，空过滤时再按才关闭选择器返回上一页；`r` 重新扫描 MUST 保留当前过滤并在结果上重新过滤。

#### Scenario: 过滤匹配与移动
- **WHEN** 存在会话 alpha（CWD `/work/a`）、beta（SessionID 以 `9f8e7d6c` 开头）与 gamma，用户按 `/` 输入 `alpha` 或 `9f8e`（大写亦可）
- **THEN** 列表只显示匹配的会话，`↑↓`/`g G`、尾行 `1/1` 计数与 `Enter` 发送目标均基于该可见列表

#### Scenario: 过滤输入不触发页面键
- **WHEN** 过滤输入激活时用户按 `r`、`q` 或 `Enter`
- **THEN** `r`/`q` 作为字符追加到查询或被 `Enter` 保留过滤，不重扫会话、不发送评论也不退出选择器

#### Scenario: 清空与关闭顺序
- **WHEN** 用户输入过滤并按 `Enter` 保留后按 `Esc`，再按一次 `Esc`；或此时运行 `r`
- **THEN** 第一次 `Esc` 清空过滤、留在选择器并恢复过滤前选中的会话，第二次 `Esc` 关闭选择器返回上一页；`r` 保留过滤并按新会话列表重新过滤；仅空白查询视为无过滤（标题无 `N of M`、可见列表为全部）

### Requirement: Claude 会话选择器过滤空结果与状态显示

过滤后无匹配时主体 MUST 居中显示 `no sessions match "<query>"` 与 `Esc clear filter` 提示且发送不执行；保留过滤或过滤输入中标题/徽标 MUST 显示 `filter` 或 `filter <query>`，尾行与标题会话数 MUST 显示基于可见列表的计数（过滤时标题附 `N of M`）。

#### Scenario: 空结果
- **WHEN** 过滤查询不匹配任何会话
- **THEN** 主体居中显示 `no sessions match "<query>"` 与 `Esc clear filter` 提示，`Enter` 不发送评论，标题显示 `0 of N`

#### Scenario: 状态徽标与计数
- **WHEN** 用户输入过滤 `alp` 并保留
- **THEN** 徽标显示 `filter alp`，尾行分子分母按可见/总数显示（如 `1/3`），清空过滤后恢复原计数

### Requirement: Claude 会话选择器键位与提示同步

键盘表 MUST 新增 `claude-filter`（`/`，帮助与 README 均由键位表同步）并把 `claude-cancel` 的 `Esc`/`q` 行为登记为“先清空保留的过滤，再返回上一页且不发送”；Claude 页的页脚提示 MUST 在默认状态包含 `claude-filter`，在过滤输入状态显示 `type`/`⌫`/`⏎`/`esc` 输入提示，映射到统一文本输入的过滤模式。

#### Scenario: 提示随状态切换
- **WHEN** Claude 会话选择器处于默认状态与过滤输入状态
- **THEN** 默认提示含 `↑↓ move`、`/ filter`、`⏎ send`、`r rescan`、`esc cancel`；过滤输入提示含 `type to filter`、`⌫ delete`、`⏎ keep`、`esc clear`；README 键位表与帮助页包含 `/ filter` 行
