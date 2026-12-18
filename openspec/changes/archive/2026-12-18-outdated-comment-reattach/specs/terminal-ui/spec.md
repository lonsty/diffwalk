# Spec Delta

## ADDED Requirements

### Requirement: 文件树 outdated 评论警告
系统 SHALL 在文件树文件行的评论计数后，对存在未解决 outdated 评论的文件以警告样式追加 `!N`（N 为该文件未解决 outdated 评论数）；现有状态区 token 顺序（已审阅 `✓`、评论计数、低关注 `low`、差异统计）与评论计数统计全部评论的惯例 MUST 保持不变，`!N` 仅作为评论计数的附加警告且 MUST NOT 改变行宽与对齐。文件不再存在未解决 outdated 评论时 MUST 移除 `!N`。

#### Scenario: 文件存在未解决 outdated 评论
- **WHEN** 某文件有 1 条未解决 active 评论与 1 条未解决 outdated 评论
- **THEN** 状态区在评论计数后以警告样式显示 `!1`，评论计数仍统计全部评论

#### Scenario: 没有 outdated 评论
- **WHEN** 某文件的评论均为 active 或已解决
- **THEN** 状态区不显示 `!` 警告标记

### Requirement: diff 页重新挂载与刷新键位
系统 SHALL 在 diff 页提供 `m` 重新挂载 outdated 评论与 `r` 刷新当前文件的快捷键：`m` 进入重新挂载模式后 MUST 只响应光标移动、`Enter` 确认重新挂载与 `Esc` 取消，其他可打印快捷键（如 `i`、`x`、`d`、`y`、`Y`、`z`）MUST NOT 触发页面普通操作；`r` MUST 重新加载并重新渲染当前文件，同时按最新文件内容重新判定该文件评论的 active 与 outdated 状态。帮助页与 `--help` MUST 列出 `m` 与 `r` 的说明；diff 页页脚在有评论时 MUST 显示评论数量，并在存在未解决 outdated 评论时显示 `K outdated`；重新挂载成功、失败或产生新的 outdated 评论时 MUST 给出可见的状态栏提示。

#### Scenario: 重新挂载键与模式隔离
- **WHEN** 当前文件存在未解决 outdated 评论，用户在 diff 页按 `m` 后按 `i` 或 `x`
- **THEN** 进入重新挂载模式，`i` 与 `x` 不打开编辑器也不切换解决状态；按 `Esc` 退出模式且不改变状态

#### Scenario: diff 页刷新当前文件
- **WHEN** 用户在 diff 页按 `r`
- **THEN** 重新加载并渲染当前文件，评论按最新文件内容重新判定为 active 或 outdated，状态栏在产生新 outdated 时给出数量提示

#### Scenario: 帮助与页脚提示
- **WHEN** 用户打开帮助页或在 diff 页查看页脚且存在未解决 outdated 评论
- **THEN** 帮助页列出 `m` 重新挂载与 `r` 刷新键位，diff 页页脚显示 `K outdated`
