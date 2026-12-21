## ADDED Requirements

### Requirement: 提交列表按页读取
系统 SHALL 提供按页读取提交历史的能力：给定 ref、已跳过的 commit 数与请求条数，返回该范围外的后续提交，并支持从第 0 条开始分页读取整段历史，MUST NOT 施加固定条数上限。

#### Scenario: 跳过并限制读取
- **WHEN** 以 skip=2、n=2 读取某分支的提交
- **THEN** 返回该分支第 3、4 新的提交（按时间从新到旧），不含前两条

#### Scenario: 超出历史尾部
- **WHEN** 请求的 skip 大于等于该分支的提交总数
- **THEN** 返回空列表，表示历史已耗尽
