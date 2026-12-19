# Spec Delta

## ADDED Requirements

### Requirement: 界面按 feature 聚合状态、行为与视图
界面模型中的评论相关状态 MUST 归属于对应的 feature 状态单元（评论存储状态、outdated 处理模式状态、评论编辑器），MUST NOT 继续作为散落字段平铺在顶层模型上；评论存取、编辑器、outdated 处理模式、导出与卡片渲染的行为与视图函数 MUST 分别组织在各自 feature 文件中；该组织约束 MUST 不改变任何键位、文案、布局、持久化格式或用户可见行为。

#### Scenario: 评论状态归属 feature 单元
- **WHEN** 检查顶层界面模型的结构定义
- **THEN** 评论集合、outdated 派生状态、折叠状态、评论 ID 计数、outdated 模式与预挂载状态不再作为顶层模型字段声明，而由内嵌的评论状态单元提供

#### Scenario: 行为与视图按 feature 分文件
- **WHEN** 查找评论编辑器、outdated 处理模式、导出或卡片渲染的实现
- **THEN** 它们分别位于各自 feature 文件，编辑器保持不依赖顶层模型的独立值类型

#### Scenario: 行为保持不变
- **WHEN** 运行完整的界面、评论、outdated 模式、导出与持久化测试
- **THEN** 所有界面输出、键位响应与持久化结果与重构前一致
