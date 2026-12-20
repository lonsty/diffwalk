# Spec Delta

## MODIFIED Requirements

### Requirement: NO_COLOR 单色模式
系统 SHALL 尊重 `NO_COLOR` 环境变量：当其存在且不是空串（任意非空值）时，界面渲染与 diff 渲染器 MUST 不输出颜色转义（所有主题颜色为空、diff 渲染结果剥离 ANSI 颜色序列），同时保留文字布局、缩进与内容；`NO_COLOR` 优先于 `DIFFWALK_THEME` 的显式或自动值。未设置或为空串时 MUST 保持现有主题行为不变。单色模式下的 diff 搜索高亮 MUST NOT 输出空的或残缺的 SGR 序列（如 `\033[48;5;m`），仍 MUST 正常定位匹配、更新光标与尾部匹配计数。

#### Scenario: NO_COLOR 关闭颜色
- **WHEN** 用户设置 `NO_COLOR=1` 启动 diffwalk
- **THEN** 界面行与 diff 内容不包含颜色 SGR 序列，页面布局、键位提示与文件内容仍完整显示

#### Scenario: NO_COLOR 优先于主题
- **WHEN** 用户同时设置 `NO_COLOR=1` 与 `DIFFWALK_THEME=dark`
- **THEN** 仍以单色模式渲染，不输出颜色

#### Scenario: NO_COLOR 搜索高亮不输出残缺转义
- **WHEN** 单色模式下在 diff 页搜索包含匹配行的查询
- **THEN** 匹配行与导航计数正常更新，渲染结果不包含 `\033[48;5;m` 等任何颜色或背景转义序列
