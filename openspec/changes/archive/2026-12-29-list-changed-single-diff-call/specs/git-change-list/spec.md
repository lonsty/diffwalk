# Spec Delta

## ADDED Requirements

### Requirement: 变更列表单次 diff 调用读取状态与行数

变更列表枚举 SHALL 用单次 `git diff --raw --numstat` 调用同时读取每个变更文件的状态（含重命名）与增删行数，MUST NOT 为相同范围重复启动独立的 name-status 与 numstat 进程；解析异常时 MUST 回退使结果与逐项调用一致。

#### Scenario: 一次调用返回状态与行数
- **WHEN** 比较范围内有新增、修改、删除、重命名与二进制文件
- **THEN** 每个文件的状态、OldPath、Added、Deleted、IsBinary 与逐项调用结果一致，且枚举只启动一次状态/行数 diff 进程

#### Scenario: 解析失败回退
- **WHEN** 合并输出的格式无法解析出预期记录
- **THEN** 枚举回退到分别读取 name-status 与 numstat，结果保持一致
