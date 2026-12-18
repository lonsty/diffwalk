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
