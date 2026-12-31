# Spec Delta

## ADDED Requirements

### Requirement: 文件树排序键与 CLI 分诊语义一致

`diff.SortOrder` SHALL 提供 `low`、`reviewed`、`unreviewed` 三种排序键，语义 MUST 与 `mark list --sort` 的同名键一致：匹配文件置前，其余按 path/name 升序，并列按 name；目录同级仍按 name 排序。

#### Scenario: diff 包排序结果

- **WHEN** 用 `SortTreeRecursive` 对含低关注、已审阅、未审阅文件的树分别按 `SortLow`、`SortReviewed`、`SortUnreviewed` 排序
- **THEN** 匹配文件分别排在同级文件前列，同类文件按 name 升序，目录仍排在文件前
