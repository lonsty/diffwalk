# Spec Delta

## ADDED Requirements

### Requirement: 评论总览页过滤态批量解决/删除

评论总览页在文本过滤或状态过滤激活时，`x` SHALL 对当前可见评论批量解决/重开（存在未解决评论则统一解决，否则统一重开），`d` 二次确认后 SHALL 删除全部可见评论；`X` SHALL 在任何情况下进入删除全部可见评论的二次确认。批量操作 MUST 通过 store 单事务执行，失败时 MUST 整批回滚并显示 notice，不留下部分变更；成功时 MUST 显示数量 notice 并刷新列表与光标。无过滤时 `x`/`d` MUST 保持单条语义。

#### Scenario: 过滤态批量解决
- **WHEN** 状态过滤为 open 且存在多条可见评论，按 `x`
- **THEN** 全部可见评论被解决，显示 `resolved N comments`，列表中按新状态重算

#### Scenario: 过滤态批量删除与取消
- **WHEN** 存在文本过滤且按 `d` 进入确认，按非 `d` 键取消或再按 `d` 确认
- **THEN** 取消不删除任何评论；确认后删除全部可见评论并显示数量 notice

#### Scenario: X 一键确认删除全部
- **WHEN** 无过滤时按 `X` 再按 `d`
- **THEN** 删除当前可见的全部评论

#### Scenario: 无过滤保持单条
- **WHEN** 无任何过滤时按 `x` 或 `d`
- **THEN** 只作用于当前选中评论
