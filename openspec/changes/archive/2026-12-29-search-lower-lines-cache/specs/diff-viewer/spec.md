# Spec Delta

## ADDED Requirements

### Requirement: 差异搜索复用预计算小写行

差异搜索 SHALL 在加载差异内容时预计算每行的小写 rune 表示并在查询变化时复用，MUST NOT 在每次查询变化时对整文件行重复大小写转换与 rune 切片转换；命中行、span 高亮与跳转结果 MUST 与逐次转换一致。

#### Scenario: 查询变化复用缓存
- **WHEN** 用户在差异页搜索输入中逐字输入或删除查询
- **THEN** 搜索复用已缓存的小写行，命中行列表与高亮范围与逐次 `ToLower` 结果一致

#### Scenario: 内容重载后缓存更新
- **WHEN** 差异内容重新加载或切换到另一个文件
- **THEN** 后续搜索使用新内容的小写行，不残留旧文件内容
