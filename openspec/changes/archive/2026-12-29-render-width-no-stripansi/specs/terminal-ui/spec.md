# Spec Delta

## ADDED Requirements

### Requirement: 渲染宽度测量直接使用转义感知宽度函数

渲染路径计算含样式文本的显示宽度 SHALL 直接使用转义感知的宽度函数（`vw`），MUST NOT 先剥离 ANSI 转义再测宽；卡片边框、标题、页眉等布局宽度 MUST 与旧实现一致。

#### Scenario: 带样式标签的卡片顶边
- **WHEN**  comment 卡片顶部边框渲染带 SGR 颜色的标题标签
- **THEN** 边框填充宽度与旧实现一致，顶边不超出卡片总宽度

#### Scenario: 页眉右侧块宽度
- **WHEN** 终端宽度使页眉需要收缩标题或右侧块
- **THEN** 宽度判定结果与旧实现一致
