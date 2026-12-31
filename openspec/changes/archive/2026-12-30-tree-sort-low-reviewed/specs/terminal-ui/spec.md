# Spec Delta

## ADDED Requirements

### Requirement: 文件树排序循环新增 low/reviewed/unreviewed

文件树页 `o` MUST 在 `name` / `changes` / `status` / `low` / `reviewed` / `unreviewed` 间正向循环，`O` MUST 反向循环；`low` 把低关注文件置前，`reviewed` 把已审阅文件置前，`unreviewed` 把未审阅文件置前，同类内按 name 升序，目录始终排在文件前且目录同级保持 name 顺序。页脚非默认排序 MUST 显示 `sort: low` / `sort: reviewed` / `sort: unreviewed`。键位单一来源表 `tree-sort` MUST 覆盖 `o` 与 `O` 并同步到帮助页与 README。

#### Scenario: 循环到 low/reviewed/unreviewed

- **WHEN** 树页从默认 `name` 起按 `o` 三次，再按 `O` 一次
- **THEN** 前三次排序依次为 `low`、`reviewed`、`unreviewed`，按 `O` 回到 `reviewed`，页脚 hint 随之变化

#### Scenario: 排序置前与并列

- **WHEN** 文件树中有低关注文件、已审阅文件与未审阅文件，切换到对应排序
- **THEN** 匹配文件排在同级文件之前，其余按 name 升序，目录仍在文件之前

#### Scenario: 光标保持与过滤组合

- **WHEN** 光标位于某文件且开启路径/审阅过滤时按 `o` 或 `O`
- **THEN** 光标保持在同一节点，仅可见文件按新排序展示
