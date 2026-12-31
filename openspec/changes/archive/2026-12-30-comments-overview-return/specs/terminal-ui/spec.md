# Spec Delta

## ADDED Requirements

### Requirement: 从评论总览跳转 diff 后返回总览页

从评论总览页按 `Enter`/`l`/`→` 或双击跳转到某条评论的 diff 行后，`Esc`/`q` MUST 返回评论总览页（而不是树页），并保留总览页的 `/` 过滤、状态过滤、排序模式与当前评论选中（按 path 与 id 找回，注释不可见时光标退回 0）；在跳转后的 diff 页用 `J`/`K` 切换文件后返回仍 MUST 回到评论总览页。从树页或鼠标打开 diff（非总览跳转）时，`Esc`/`q` 仍 MUST 返回树页；总览页自身的 `Esc` 清过滤层级不变。该返回行为 MUST NOT 改变 diff 页既有清理（折叠/搜索/编辑器状态重置）与普通返回路径。

#### Scenario: 总览跳转后返回
- **WHEN** 总览页设置状态过滤与排序后按 `Enter` 跳转到某条评论的 diff，再按 `Esc`
- **THEN** 回到评论总览页，过滤、状态过滤、排序与选中评论保持不变

#### Scenario: 普通打开仍回树
- **WHEN** 从树页打开某个文件的 diff 后按 `Esc`
- **THEN** 回到树页而不是评论总览页

#### Scenario: 切文件后仍回总览
- **WHEN** 从总览跳转到 diff 后按 `J` 切到下一个文件，再按 `Esc`
- **THEN** 返回评论总览页
