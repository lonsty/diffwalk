# Spec Delta

## ADDED Requirements

### Requirement: reviewed 标记持久化跳过未变化路径

保存 reviewed 标记 SHALL 只对新增、指纹变化或需要删除的路径执行数据库写操作，MUST NOT 对已保存且指纹未变的 reviewed 路径重复 upsert；保存后该范围的标记集合与指纹 MUST 与输入一致，未提及的其他路径 MUST 保持原样。

#### Scenario: 重复保存只写变化项
- **WHEN** 用户切换一个文件 reviewed 标记而其余已读文件的指纹未变
- **THEN** 保存只写入该变化文件（及必要删除），其余已读标记保持不变且不产生重复写入

#### Scenario: 指纹变化或取消标记仍需更新
- **WHEN** 已读文件的指纹变化或用户取消 reviewed 标记
- **THEN** 对应行的指纹被更新或该行被删除，与旧实现结果一致
