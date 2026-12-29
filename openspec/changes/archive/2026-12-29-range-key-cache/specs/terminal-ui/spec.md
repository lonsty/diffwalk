# Spec Delta

## ADDED Requirements

### Requirement: 比较范围键按输入缓存

`rangeKey` SHALL 在比较输入（repo、compare 模式、base/head ref 与 checked-out 分支）未变化时复用上次计算的范围键，MUST NOT 在每次视图渲染或标记持久化时重复调用 git 解析 rev；输入变化后 MUST 重新计算并反映新的范围键。

#### Scenario: 渲染与持久化复用缓存
- **WHEN** 模型已计算范围键后重复渲染页面或持久化 reviewed 标记，且比较输入未变
- **THEN** 返回与直接调用 `reviewIdentity` 相同的范围键，且不产生新的 rev-parse 子进程

#### Scenario: 比较输入变化后刷新
- **WHEN** 用户切换 base/head、切换 compare 模式或 checked-out 分支变化
- **THEN** 下次 `rangeKey` 计算反映新输入，不复用旧缓存值
