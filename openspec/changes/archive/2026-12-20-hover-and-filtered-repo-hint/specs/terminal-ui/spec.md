## ADDED Requirements

### Requirement: outdated 模式鼠标悬停不重读评论存储
outdated 评论处理模式（`m`）下，鼠标移动（motion）事件 MUST 只更新悬停高亮，MUST NOT 读取或替换评论状态与数据库；评论重读与存在性校验 MUST 仅在按下/滚轮等非 motion 鼠标事件与键盘操作时发生。

#### Scenario: 悬停移动不触发评论重读
- **WHEN** 用户在 outdated 模式下移动鼠标划过代码行
- **THEN** 悬停高亮随之更新，内存中的评论集合不发生替换或新增

### Requirement: 仓库选择页过滤保留态页脚提示可用操作
仓库选择页存在保留的过滤（输入态已退出而 `filter` 非空）时，页脚 MUST 显示过滤视图下实际可用的操作提示（移动、打开、编辑过滤、清除过滤、退出），MUST NOT 展示在过滤视图下无效的折叠提示（`Tab fold`）。

#### Scenario: 过滤保留后的页脚提示
- **WHEN** 用户在仓库选择页按 `/` 输入过滤并按 `Enter` 保留过滤
- **THEN** 页脚显示 `↑↓ move  ⏎ open  / edit filter  Esc clear  q quit`，不显示 `fold`
