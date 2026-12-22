## ADDED Requirements

### Requirement: v 键委托 yazi 浏览全部文件
系统 SHALL 在文件树页与 diff 页提供 `v` 键：在当前仓库根目录查找 PATH 中的 `yazi`，找到时以仓库根目录为参数启动 yazi 并让出终端，退出 yazi 后 MUST 回到启动前的页面与状态（光标、视口、diff 内容、评论、审阅标记、搜索均不变）；yazi 退出异常 MUST 不崩溃并在状态栏报告错误。`v` MUST 进入键位表单一来源，帮助页、`--help` 与 README 键位表同步列出；`f` MUST 保持「整文件 diff 上下文」原义。未安装 yazi 时按 `v` MUST 不改变页面状态，并在状态栏提示 `yazi not found · install yazi to browse all files`。

#### Scenario: 从文件树页打开 yazi
- **WHEN** 仓库已安装 yazi，用户在文件树页按 `v`
- **THEN** 终端切换到 yazi（工作目录为仓库根），退出 yazi 后回到文件树页且光标与折叠状态不变

#### Scenario: 从 diff 页打开 yazi
- **WHEN** 仓库已安装 yazi，用户在 diff 页按 `v`
- **THEN** 终端切换到 yazi，退出后回到 diff 页且当前文件、光标与滚动位置不变

#### Scenario: 未安装 yazi
- **WHEN** PATH 中找不到 yazi，用户按 `v`
- **THEN** 不启动外部进程、页面状态不变，状态栏提示 `yazi not found · install yazi to browse all files`

#### Scenario: yazi 运行失败
- **WHEN** yazi 启动后以错误退出
- **THEN** diffwalk 回到原页面并在状态栏显示启动失败原因
