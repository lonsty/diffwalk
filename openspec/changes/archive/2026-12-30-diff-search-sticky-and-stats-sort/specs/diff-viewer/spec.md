# Spec Delta

## ADDED Requirements

### Requirement: diff 搜索查询跨文件保持

diff 页存在已提交（保留）的搜索查询时，按 `J`/`K` 切换相邻文件 MUST 保留该查询并在新文件加载完成后重新计算命中与高亮；搜索输入框激活时 `J`/`K` 仍是普通输入字符（不切换文件）。保留的查询在新文件 diff 无命中时 MUST 显示无命中状态并可按既有整文件回退逻辑按 Enter 切换整文件视图；返回树、打开 ref picker（`b`/`h`）、`r` 重载与 `Esc` 清空 MUST 清空查询；`f` 整文件切换保留查询并在新视图重算命中。

#### Scenario: J 保留查询并重算命中
- **WHEN** 当前文件搜索 `foo` 后按 `J` 切到下一个文件
- **THEN** `searchQuery` 仍为 `foo`，新文件命中数按新 diff 重算，光标跳到首个命中

#### Scenario: 新文件无命中
- **WHEN** 保留查询的文件在新文件中无 diff 命中
- **THEN** footer 显示 no match 状态，不自动切换整文件视图

#### Scenario: 返回树清空
- **WHEN** 保留查询后按 `Esc` 返回树
- **THEN** searchQuery 清空
