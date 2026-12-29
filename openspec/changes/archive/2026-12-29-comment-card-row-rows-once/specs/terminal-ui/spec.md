# Spec Delta

## ADDED Requirements

### Requirement: 内联注释卡片逐行渲染复用取行结果

渲染一张内联注释卡片的多个 body 行时 SHALL 只获取一次卡片 body 行列表并复用该结果，MUST NOT 为同一张卡片的每一行重复构造内容 key 与缓存查找；卡片显示、换行与高度 MUST 与旧实现一致。

#### Scenario: 多行卡片渲染只取一次行列表
- **WHEN** diff 视图中一张包含多行正文的注释卡片可见
- **THEN** 该卡片各 body 行渲染结果与逐行取行一致，且只进行一次行列表解析/缓存查找

#### Scenario: 内容变化后卡片重新换行
- **WHEN** 注释内容或卡片宽度变化
- **THEN** 卡片行列表按新内容/宽度重新计算，不发生陈旧缓存复用
