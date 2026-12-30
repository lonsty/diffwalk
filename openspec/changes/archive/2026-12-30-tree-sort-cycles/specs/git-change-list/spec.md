# Spec Delta

## ADDED Requirements

### Requirement: 文件树可按改动量与状态排序
diff 层 SHALL 提供文件树排序：在保留“目录优先”层级结构的前提下，同层文件可按名称（默认，保持 BuildTree 原序）、改动量（`Added+Deleted` 降序，平局名称升序）或状态（Added、Modified、Deleted、Renamed、Untracked 固定序，平局名称升序）排序；目录之间仍按名称升序。排序 MUST NOT 修改输入节点切片或共享的基础树节点，排序后的树经 PruneTree 过滤后 MUST 保持同一顺序。

#### Scenario: 改动量排序
- **WHEN** 同目录下文件改动量为 3、10、10（后两者名称 b.go、a.go），按改动量排序
- **THEN** 顺序为 10(a.go)、10(b.go)、3

#### Scenario: 状态排序与目录优先
- **WHEN** 同层同时有目录与文件并按状态排序
- **THEN** 目录仍排在文件之前，文件按 A、M、D、R、? 顺序，平局按名称
