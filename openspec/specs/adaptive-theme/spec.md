# adaptive-theme Specification

## Purpose

提供按终端背景自动选择深色/浅色主题的能力，并允许显式指定主题；选择结果同时驱动 diffwalk 界面与 diff 渲染器的配色。

## Requirements

### Requirement: 主题自适应选择
系统 SHALL 通过 `DIFFWALK_THEME` 选择主题：`auto`（默认，未设置或空串等价）根据终端默认背景判断深浅并选用 `dark` 或 `light`；`dark`、`light` 显式指定（大小写不敏感）；未知值 MUST 回退到 `dark`。检测不到或终端不支持背景查询时 MUST 回退 `dark`。选定的主题 MUST 同时用于界面渲染与 diff 渲染器（浅色传 `--light`、深色传 `--dark`）。

#### Scenario: 自动选择浅色主题
- **WHEN** `DIFFWALK_THEME=auto` 且终端背景被判定为浅色
- **THEN** 使用 `light` 主题渲染界面，diff 渲染器收到 `--light`

#### Scenario: 自动选择深色主题
- **WHEN** `DIFFWALK_THEME=auto` 且终端背景为深色或无法检测
- **THEN** 使用 `dark` 主题渲染界面，diff 渲染器收到 `--dark`

#### Scenario: 显式覆盖与未知值
- **WHEN** 用户设置 `DIFFWALK_THEME=light`、`DIFFWALK_THEME=dark` 或未知值
- **THEN** `light`/`dark` 按指定生效且不查询终端；未知值回退到 `dark`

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
