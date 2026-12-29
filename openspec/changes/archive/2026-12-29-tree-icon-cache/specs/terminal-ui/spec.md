# Spec Delta

## ADDED Requirements

### Requirement: 文件树行图标按路径缓存

文件树文件行渲染 SHALL 复用按路径预计算的图标（含 Icons 开关关闭时的占位），MUST NOT 在每个可见行每帧重复解析路径基名/扩展名并查表；文件集变更（reload/过滤重建）后缓存 MUST 反映最新路径，图标显示 MUST 与逐次查找一致。

#### Scenario: 重复渲染复用图标缓存
- **WHEN** 用户在文件树页滚动、移动光标或悬停触发多次重绘
- **THEN** 各文件行图标与 `iconFor` 直接查找一致，不重复路径解析

#### Scenario: 重新加载后缓存更新
- **WHEN** 变更列表重新加载包含新文件路径
- **THEN** 新路径图标正确显示，旧缓存不残留
