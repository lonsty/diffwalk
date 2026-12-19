# Spec Delta

## MODIFIED Requirements

### Requirement: 异步 diff 加载与渲染
系统 SHALL 在后台加载并渲染当前文件的 diff，不阻塞按键处理；旧的加载结果在用户已切换到其他请求后 MUST 被丢弃。渲染宽度随终端宽度变化，窄终端 MUST 保持在可读的统一布局，宽终端 MAY 使用并排布局。调用渲染器 MUST 隔离用户 gitconfig（`--no-gitconfig`）、按当前主题传 `--dark`/`--light`，并把原始 tab 统一按 4 个空格展开（`--tabs 4`）。连续到达的终端尺寸变化 MUST 合并为一次重新渲染（防抖），只按最后一个尺寸渲染，期间到达的过期重渲染结果 MUST 被丢弃。

#### Scenario: 切换文件不被阻塞
- **WHEN** 用户在一个大文件 diff 加载期间按下下一文件键
- **THEN** 界面立即响应并丢弃先前请求的结果，只显示最新文件

#### Scenario: 终端宽度变化
- **WHEN** 终端宽度改变且 diff 页面已打开
- **THEN** 当前 diff 按新宽度重新渲染

#### Scenario: 连续缩放合并为一次重渲染
- **WHEN** 用户拖拽终端窗口连续触发多次尺寸变化
- **THEN** 只在最后一次尺寸稳定后重新调用一次渲染器，之前的尺寸变化不各自启动渲染进程

#### Scenario: 用户 gitconfig 不影响行号解析
- **WHEN** 用户 `~/.gitconfig` 的 `[delta]` 配置了自定义行号格式或并排开关
- **THEN** 渲染输出仍使用 diffwalk 决定的行号格式与布局，评论锚点解析不失效

#### Scenario: tab 缩进按 4 空格展开
- **WHEN** diff 代码行包含制表符缩进（一个或多个 `\t`）
- **THEN** 渲染结果中每个制表符展开为 4 个空格，不沿用 delta 默认的 8 空格
