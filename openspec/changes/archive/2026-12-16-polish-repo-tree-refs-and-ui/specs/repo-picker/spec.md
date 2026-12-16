# Spec Delta

## ADDED Requirements

### Requirement: 仓库树节点图标
系统 SHALL 在仓库选择页的仓库树中为目录节点与仓库叶子节点使用各自合适的 Nerd Font 图标：目录节点 MUST 继续使用文件夹展开/折叠图标，仓库叶子节点 MUST 使用专用仓库图标而不是按路径扩展名回退到普通文件图标。当 `DIFFWALK_ICONS=0` 关闭图标时，仓库叶子节点 MUST 保持占位宽度使各行对齐且不显示 Nerd Font 字形。

#### Scenario: 仓库行使用专用仓库图标
- **WHEN** 仓库选择页渲染一个名为 `diffwalk` 的仓库叶子节点且启用图标
- **THEN** 仓库名左侧显示仓库专用图标，而不是普通文件图标或未知扩展名回退图标

#### Scenario: 关闭图标时保持对齐
- **WHEN** `DIFFWALK_ICONS=0` 时渲染仓库选择页
- **THEN** 目录与仓库行仍保持一致的缩进与列宽，不包含 Nerd Font 私有区字形
