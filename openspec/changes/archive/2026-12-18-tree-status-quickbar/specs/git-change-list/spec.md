# Spec Delta

## ADDED Requirements

### Requirement: 显式非交互 fetch
系统 SHALL 提供一个显式触发的非交互 `git fetch --all` 操作，仅在用户明确请求时调用，启动与普通重载 MUST NOT 自动执行；执行 MUST 非交互（`GIT_TERMINAL_PROMPT=0`，禁止凭证/SSH 交互提示）并带超时，超时 MUST 返回错误而不是无限等待。fetch 成功 MUST 更新远端跟踪引用以供后续 ref/HEAD 查询使用，但 MUST NOT 修改工作区文件或本地分支；失败/无远端/超时 MUST 返回可显示的错误信息而不是 panic。

#### Scenario: 显式触发并更新远端引用
- **WHEN** 远端有新提交，用户触发 fetch
- **THEN** 命令以非交互方式执行并成功返回，之后读取 `origin/<branch>` 得到新提交

#### Scenario: 远端不可达
- **WHEN** 远端不可达或仓库没有远端
- **THEN** 操作在超时/失败后返回错误信息，不阻塞也不崩溃

#### Scenario: 不自动执行
- **WHEN** 仓库启动、加载变更列表或普通重载
- **THEN** 不调用 fetch，不产生网络访问
