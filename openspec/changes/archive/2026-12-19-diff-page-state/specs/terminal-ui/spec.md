# Spec Delta

## ADDED Requirements

### Requirement: diff 页状态与模态优先级单一归属
diff 页的显示、加载、光标、搜索与点击状态 MUST 归属于对应的内嵌状态单元，MUST NOT 作为散落字段直接声明在顶层模型上；diff 页模态（评论编辑器、outdated 处理模式、搜索、帮助）的优先级判断 MUST 通过统一的判断函数表达，MUST NOT 在按键、鼠标、状态栏与提示中各自重复书写同一条件；该组织约束 MUST 不改变任何键位、文案、布局或用户可见行为。

#### Scenario: diff 与搜索状态归属状态单元
- **WHEN** 检查顶层界面模型的结构定义
- **THEN** diff 路径与显示列表、光标与滚动、加载代际与整文件开关、点击记录以及搜索状态由内嵌的 diff 与搜索状态单元提供，而非顶层字段

#### Scenario: 模态条件集中判断
- **WHEN** 查找 diff 编辑器打开、outdated 模式激活或搜索激活的判断
- **THEN** 按键分发、鼠标分发、按键处理与页面提示复用同一组判断函数

#### Scenario: 行为保持不变
- **WHEN** 运行完整的 diff、搜索、outdated、编辑器与鼠标测试
- **THEN** 所有界面输出与交互结果与重构前一致
