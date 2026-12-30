# Spec Delta

## ADDED Requirements

### Requirement: 树页 o 键循环排序并保持光标
树页 SHALL 接受 `o` 键循环切换排序模式 `name → changes → status → name`，切换后 MUST 重建文件树（基础树骨架缓存以排序模式及排序相关字段为键）并保持光标停留在切换前的同一节点（同时匹配路径与目录/文件类型）；路径过滤、review-state 过滤、低关注显示与目录折叠 MUST 与排序共同生效；排序模式 MUST 跨 reload 保留且不写入存储。`changes` 排序按 `Added+Deleted` 降序（平局名称序）；`status` 排序按 Added、Modified、Deleted、Renamed、Untracked（零状态与 Modified 同序，平局名称序）。

#### Scenario: 循环切换排序
- **WHEN** 树页依次按 `o`
- **THEN** 排序依次为 `changes`、`status`、`name`，文件行顺序随比较器变化且目录仍在文件之前

#### Scenario: 按键循环并保持光标
- **WHEN** 光标位于某文件行，用户按 `o`
- **THEN** 排序切到 changes，基础树按新排序重建，光标仍落在该文件行（若可见）

#### Scenario: 排序与过滤组合
- **WHEN** 开启路径过滤与 reviewed 过滤后切换排序
- **THEN** 仅可见文件参与过滤后按新排序展示

### Requirement: 树页排序页脚提示与键位文档
排序为默认 `name` 时 idle 页脚 MUST 保持原样（不增加排序提示、不挤占键位宽度）；非默认排序时 idle 页脚 MUST 显示当前排序（`sort: changes`/`sort: status`）。键位单一来源表 MUST 新增 `tree-sort` 条目（`o`，tree 上下文），帮助页与 README 键位块 MUST 经同一来源生成并包含该条目。

#### Scenario: 默认与非默认排序页脚
- **WHEN** 树页在默认排序与 `changes` 排序下查看页脚
- **THEN** 默认页脚不含 `sort:` 且仍显示 `? help`；`changes` 页脚含 `o sort: changes`
