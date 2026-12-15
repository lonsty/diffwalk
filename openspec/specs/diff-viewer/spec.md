# diff-viewer Specification

## Purpose

在终端中完整展示单个文件的 diff：异步加载、经由格式化器渲染为带行号的文本、支持滚动、hunk 跳转与文本搜索，并在文件切换、缩放与模式切换时保持响应性。

## Requirements

### Requirement: 异步 diff 加载与渲染
系统 SHALL 在后台加载并渲染当前文件的 diff，不阻塞按键处理；旧的加载结果在用户已切换到其他请求后 MUST 被丢弃。渲染宽度随终端宽度变化，窄终端 MUST 保持在可读的统一布局，宽终端 MAY 使用并排布局。

#### Scenario: 切换文件不被阻塞
- **WHEN** 用户在一个大文件 diff 加载期间按下下一文件键
- **THEN** 界面立即响应并丢弃先前请求的结果，只显示最新文件

#### Scenario: 终端宽度变化
- **WHEN** 终端宽度改变且 diff 页面已打开
- **THEN** 当前 diff 按新宽度重新渲染

### Requirement: 滚动与定位
系统 SHALL 支持逐行滚动、半页滚动、跳到顶部与底部，并显示当前位置（行范围或进度）。当当前文件没有可见 diff 内容时，系统 MUST 显示说明而不是空白页面。

#### Scenario: 半页滚动
- **WHEN** 用户在 diff 页面按下向下半页键
- **THEN** 视图向下滚动半屏并保持在内容范围内

#### Scenario: 空 diff
- **WHEN** 当前文件的 diff 渲染后没有任何可见行
- **THEN** 页面显示“no changes in this file”及当前模式说明

### Requirement: hunk 跳转
系统 SHALL 提供跳到下一个与上一个变更 hunk 起始位置的键位；当前已在最后一个 hunk 时，跳到下一个 MUST 停留在最后一个 hunk，在第一个 hunk 时跳到上一个 MUST 停留在第一个 hunk。

#### Scenario: 跳到下一个 hunk
- **WHEN** 用户按下跳到下一个 hunk 的键
- **THEN** 视口定位到当前之后的第一个 hunk 起始行

#### Scenario: 边界停留
- **WHEN** 用户已在最后一个 hunk 时再次跳到下一个 hunk
- **THEN** 视口保持不变，不越界

### Requirement: diff 内搜索
系统 SHALL 支持在 diff 页面进入搜索模式并输入查询串，匹配 MUST 忽略颜色等不可见序列且大小写不敏感。搜索期间输入的可打印字符 MUST 进入查询串而不是触发快捷键；系统 MUST 高亮可见匹配并自动定位到首个匹配，支持在匹配之间前后移动，退出搜索 MUST 清除高亮并恢复普通键位。

#### Scenario: 输入搜索并定位
- **WHEN** 用户在 diff 页面按下搜索键并输入查询串
- **THEN** 可打印字符进入查询串，首个匹配被高亮且视口滚动到它

#### Scenario: 搜索中的快捷键隔离
- **WHEN** 搜索模式下输入包含 `n` 或 `q` 在内的字符
- **THEN** 这些字符作为查询内容处理，不触发文件切换或退出

#### Scenario: 匹配间导航
- **WHEN** 存在多个匹配且用户按下下一个匹配键
- **THEN** 当前匹配向下移动并在到达末尾时回绕或停住，且视口跟随

#### Scenario: 无匹配
- **WHEN** 查询串没有任一匹配
- **THEN** 页面显示无匹配提示，不移动视口且不崩溃

#### Scenario: 退出搜索
- **WHEN** 用户按下退出键
- **THEN** 高亮清除，普通键位恢复

### Requirement: 相邻文件导航
系统 SHALL 支持从 diff 页面直接切换到可见列表中的下一个或上一个文件，跳转保持在同一渲染模式，并在到达列表边界时不做任何事。

#### Scenario: 下一个文件
- **WHEN** 用户在 diff 页面按下下一个文件键
- **THEN** 打开可见文件列表中的下一个文件并保持在 diff 页面
