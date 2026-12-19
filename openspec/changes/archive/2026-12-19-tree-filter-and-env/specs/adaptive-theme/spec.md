# Spec Delta

## ADDED Requirements

### Requirement: NO_COLOR 单色模式
系统 SHALL 尊重 `NO_COLOR` 环境变量：当其存在且不是空串（任意非空值）时，界面渲染与 diff 渲染器 MUST 不输出颜色转义（所有主题颜色为空、diff 渲染结果剥离 ANSI 颜色序列），同时保留文字布局、缩进与内容；`NO_COLOR` 优先于 `DIFFWALK_THEME` 的显式或自动值。未设置或为空串时 MUST 保持现有主题行为不变。

#### Scenario: NO_COLOR 关闭颜色
- **WHEN** 用户设置 `NO_COLOR=1` 启动 diffwalk
- **THEN** 界面行与 diff 内容不包含颜色 SGR 序列，页面布局、键位提示与文件内容仍完整显示

#### Scenario: NO_COLOR 优先于主题
- **WHEN** 用户同时设置 `NO_COLOR=1` 与 `DIFFWALK_THEME=dark`
- **THEN** 仍以单色模式渲染，不输出颜色
