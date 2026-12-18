# Spec Delta

## MODIFIED Requirements

### Requirement: diff 页重新挂载与刷新键位
系统 SHALL 在 diff 页提供 `m` outdated 评论处理与 `r` 刷新当前文件的快捷键：`m` 进入模式后 MUST 只响应光标移动、`Enter`、`s`/`S`/`Tab`、`x`、`d`、`Esc`，其他可打印快捷键（如 `i`、`z`、`y`、`Y`）MUST NOT 触发页面普通操作；`r` MUST 重新加载并重新渲染当前文件，同时按最新文件内容重新判定该文件评论的 active 与 outdated 状态。帮助页与 `--help` MUST 列出 `m` 与 `r` 的说明；diff 页页脚在有评论时 MUST 显示评论数量，并在存在未解决 outdated 评论时显示 `K outdated`；重新挂载成功、失败或产生新的 outdated 评论时 MUST 给出可见的状态栏提示。

#### Scenario: 重新挂载键与模式隔离
- **WHEN** 当前文件存在未解决 outdated 评论，用户在 diff 页按 `m` 后按 `i` 或 `z`
- **THEN** 进入模式，`i` 与 `z` 不打开编辑器也不切换折叠；按 `Esc` 退出模式且不改变状态

#### Scenario: diff 页刷新当前文件
- **WHEN** 用户在 diff 页按 `r`
- **THEN** 重新加载并渲染当前文件，评论按最新文件内容重新判定为 active 或 outdated，状态栏在产生新 outdated 时给出数量提示

#### Scenario: 帮助与页脚提示
- **WHEN** 用户打开帮助页或在 diff 页查看页脚且存在未解决 outdated 评论
- **THEN** 帮助页列出 `m` 处理模式与 `r` 刷新键位，diff 页页脚显示 `K outdated`

#### Scenario: 模式内处置键
- **WHEN** 模式打开时用户按 `s`、`x` 或 `d`
- **THEN** 分别执行跳过、resolve 或删除当前 outdated 评论，不触发普通模式的页面操作

## ADDED Requirements

### Requirement: outdated 评论处理模式信息卡
outdated 评论处理模式（`m`）非预挂载时，diff 视图正文底部 MUST 固定显示当前评论的信息卡，不随代码滚动；信息卡 MUST 显示评论 ID、当前序号 `i/n`、原行标签（`was new N` 或 `was old N`）、原代码引用行与评论正文，并沿用评论卡片配色与边框。信息卡高度 MUST 被限制以保证代码区至少保留 3 行可见。

#### Scenario: 底部信息卡显示当前评论上下文
- **WHEN** 用户按 `m` 进入模式
- **THEN** diff 视图底部显示信息卡，呈现评论 ID、序号、原行标签、原代码引用与正文

#### Scenario: 原行标签与引用
- **WHEN** 当前评论原锚点在 new 侧第 12 行、原代码为 `TWO`
- **THEN** 信息卡显示 `was new 12` 与包含 `TWO` 的原代码引用行

#### Scenario: 滚动时信息卡固定
- **WHEN** 模式中用户移动光标或滚动代码
- **THEN** 代码在信息卡上方的视口内滚动，信息卡固定在正文底部

#### Scenario: 小终端保留代码行
- **WHEN** 终端正文高度很小而信息卡内容需要多行换行
- **THEN** 信息卡高度被裁到上限，代码区仍至少保留 3 行

### Requirement: outdated 评论处理模式状态栏与键位提示
outdated 评论处理模式下底部状态栏 MUST 显示当前评论 ID、序号/总数与摘要及操作提示（移动、`Enter` 挂载、`s` 跳过、`x` resolve、`d` 删除、`Esc` 退出）；diff 页页脚键位提示 MUST 列出这些键位并反映当前评论序号；跳过、解决、删除与挂载成功/失败 MUST 给出状态栏提示。

#### Scenario: 模式状态栏
- **WHEN** 用户按 `m` 进入模式
- **THEN** 状态栏显示当前评论 ID、序号/总数、摘要以及挂载/跳过/解决/删除/退出提示

#### Scenario: 页脚键位提示
- **WHEN** 模式打开时查看 diff 页页脚
- **THEN** 页脚列出 `Enter` 挂载、`s` 跳过、`x` resolve、`d` 删除、`Esc` 退出

#### Scenario: 处置结果提示
- **WHEN** 用户跳过、resolve、删除或挂载当前评论
- **THEN** 状态栏显示对应结果提示，如 `reattached c1 to new 5`、`skipped c1`、`resolved c2`、`deleted c3`
