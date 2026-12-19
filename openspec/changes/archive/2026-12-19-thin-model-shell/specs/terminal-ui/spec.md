# Spec Delta

## ADDED Requirements

### Requirement: 顶层模型为薄壳
顶层界面模型 MUST 只保留基础设施依赖、独立组件值类型与内嵌的 feature 状态单元；变更列表与 ref、header 瞬态输入、帧与状态栏反馈、点击与悬停输入、diff、搜索、评论与 outdated 状态 MUST 均由内嵌状态单元承载，MUST NOT 作为平铺字段直接声明在顶层模型上；该组织约束 MUST 不改变任何键位、文案、布局、持久化格式或用户可见行为。

#### Scenario: 顶层模型字段归属
- **WHEN** 检查顶层界面模型的结构定义
- **THEN** 其直接字段只有基础设施（仓库、选项、主题、存储）、独立组件值（编辑器、ref 选择器、仓库选择器、Claude 选择器、起始目录与返回页、退出标记）与内嵌状态单元

#### Scenario: feature 状态单元覆盖全部状态
- **WHEN** 查找变更列表/ref/快速栏/忽略规则/刷新与 fetch、header 输入、帧与 notice/确认/帮助、点击与悬停、diff、搜索、评论、outdated 模式的状态
- **THEN** 它们分别位于 changeList、header、frame、input、diff、search、comment、outdated 状态单元中

#### Scenario: 行为保持不变
- **WHEN** 运行完整的界面、交互、导出与持久化测试
- **THEN** 所有界面输出与交互结果与重构前一致
