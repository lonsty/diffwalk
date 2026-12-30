# Spec Delta

## ADDED Requirements

### Requirement: 仓库状态段与 ref picker 行列拼装使用单 Builder 并保持字节一致

`repoStatusSegments`、`treeStatusSegments`、ref picker 分支行与提交行（含 gutter、分支标签、短哈希、作者、时间、主题裁剪、列头与过滤计数）MUST 使用预分配的 `strings.Builder`/`lineBuilder` 写入各段，MUST NOT 通过 `[]string`+`strings.Join` 或多层 `+` 拼接临时串；输出（含 empty/clean/ahead/behind/分离 HEAD/远程分支/选中焦点/hover，以及列宽裁剪与填充）MUST 与旧实现逐字节一致。

#### Scenario: 状态段逐字节一致
- **WHEN** 对任意 Staged/Modified/Untracked/Ahead/Behind 组合调用新旧状态段实现
- **THEN** 输出字符串完全相同（空仓库为空串）

#### Scenario: picker 行列逐字节一致
- **WHEN** 对同一 picker 状态分别调用新旧分支行/提交行/列头实现
- **THEN** 在所有主题、图标、宽度、焦点列、搜索过滤与远程分支下字符串完全相等
