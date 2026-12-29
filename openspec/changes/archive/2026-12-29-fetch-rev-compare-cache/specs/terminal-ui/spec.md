# Spec Delta

## ADDED Requirements

### Requirement: fetch 后 ref 变化判定复用解析结果

fetch 成功后的 ref 变化判定 SHALL 复用已解析的 commit（如批量或缓存解析），MUST NOT 对同一 base/head rev 在 fetch 前后各自重复启动多个 `rev-parse` 进程；当 base 或 head 指向的提交发生变化时 MUST 触发 reload，未变化时 MUST 提示已最新。

#### Scenario: fetch 后 ref 未移动
- **WHEN** 用户执行显式 fetch 成功且 base/head 指向的提交未变
- **THEN** 判定不触发 reload，提示 up to date，且比较过程不重复解析同一 rev

#### Scenario: fetch 后 base 或 head 移动
- **WHEN** fetch 后 base 或 head 分支指向新提交
- **THEN** 触发 reload 并将 refs updated 提示显示在状态栏
