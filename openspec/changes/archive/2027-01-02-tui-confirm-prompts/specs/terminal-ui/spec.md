# Spec Delta

## ADDED Requirements

### Requirement: 确认提示徽章与键帽样式
TUI 在二次确认态（删除评论、批量删除评论、生成默认 ignore 配置、编辑器丢弃确认、编辑器退出确认）SHALL 在状态栏左侧显示 `[confirm]` 模式徽章（危险操作为错误色 `theme.Deleted`，非破坏操作为警示色 `theme.Modified`），主区 SHALL 以对应警示色显示问句并紧接键帽式动作（确认键粗体主体色，`confirm · <取消/继续说明>` 为弱化色），纯文本 MUST 与既有提示逐字一致（沿用 ` · ` 分隔），MUST 保持状态栏三段式布局与窄终端裁剪优先级；确认键、取消键（任意其它键取消并消耗）及取消后的 notice MUST 保持不变；monochrome 主题 MUST 只保留粗体而不输出颜色 SGR。

#### Scenario: 删除评论确认提示
- **WHEN** 在 diff 页或评论总览页按 `d` 进入删除确认
- **THEN** 状态栏左侧出现红色 `[confirm]` 徽章，主区以警示色显示 `delete comment?`、粗体键帽 `d` 与弱化 `confirm · any other key cancel`，再次按 `d` 删除，按其它键取消并显示 `delete cancelled`

#### Scenario: 批量删除与 ignore 配置确认
- **WHEN** 在评论总览页按 `X` 或按过滤批量删除，或在树页按 `I` 生成 ignore 配置
- **THEN** 左侧显示 `[confirm]` 徽章，主区显示带数量的问句或 `write default ignore config?` 及对应确认键键帽（`d` / `I`），取消后显示原 notice

#### Scenario: 编辑器丢弃与退出确认
- **WHEN** 编辑器有未保存修改时按 `Esc` 或 `Ctrl+C`
- **THEN** 状态栏显示 `[confirm]` 徽章与键帽化的 `discard unsaved comment?` / `quit diffwalk?` 提示（`Esc` / `Ctrl+C` 键帽），第二次同键确认，其它键继续编辑

#### Scenario: 窄终端与单色主题
- **WHEN** 终端很窄或使用 `NO_COLOR`
- **THEN** 徽章与右侧 tail 优先保留、主区裁剪不溢出；mono 主题下无颜色 SGR，键帽保持粗体
