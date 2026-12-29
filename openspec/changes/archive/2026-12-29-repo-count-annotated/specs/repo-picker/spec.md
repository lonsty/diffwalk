# Spec Delta

## ADDED Requirements

### Requirement: 仓库选择页标题复用缓存总数

仓库选择页标题显示的总仓库数（`N repos` / `M/N repos` 的 N）SHALL 复用扫描安装时缓存的仓库总数，MUST NOT 在每次渲染标题时递归遍历仓库树重新计数；重新扫描或进入新扫描根后总数 MUST 反映最新树，显示文本 MUST 与逐次遍历一致。

#### Scenario: 标题渲染不再遍历树
- **WHEN** 仓库选择页在同一扫描结果上重复渲染标题（过滤输入、光标移动等）
- **THEN** 总数取自缓存，未过滤时显示 `N repos`，过滤时显示 `M/N repos`
#### Scenario: 重新扫描后总数更新
- **WHEN** 仓库选择页重新扫描得到不同数量的仓库
- **THEN** 标题中的总数反映新的仓库列表
