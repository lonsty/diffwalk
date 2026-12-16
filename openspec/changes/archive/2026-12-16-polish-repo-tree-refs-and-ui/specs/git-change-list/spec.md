# Spec Delta

## RENAMED Requirements

- FROM: `### Requirement: 噪声文件归类`
- TO: `### Requirement: 低关注文件归类`

## MODIFIED Requirements

### Requirement: 比较范围解析
系统 SHALL 支持两种比较模式并默认使用 two-dot：two-dot 直接比较源端与目标端（即 `git diff source target`；目标端为 working tree 时比较源端与工作区）；three-dot 先用 `git merge-base` 找到分叉点，再比较分叉点与目标端，使分叉点之后的源端提交不进入结果。当两段历史没有共同祖先时，系统 MUST 在 three-dot 模式下回退到源端自身作为比较起点，而不是报错终止。目标端为 working tree 时，未跟踪文件 MUST 计入变更集合（状态为新增）；比较两个 ref 时未跟踪文件 MUST 被排除。比较模式 MUST 可通过启动参数、环境变量或界面快捷键选择。

#### Scenario: 比较两个分支
- **WHEN** 用户选择源端 `origin/master` 与目标端 `feature/x` 并处于 three-dot 模式
- **THEN** 系统先求 `origin/master` 与 `feature/x` 的 merge-base，再比较 merge-base 与 `feature/x`，`origin/master` 在分叉后新增的提交不出现在结果中

#### Scenario: 默认 two-dot 直接比较
- **WHEN** 用户以默认模式选择源端 `source` 与目标端 `target`
- **THEN** 系统直接比较 `source` 与 `target`，两端内容相同的文件相互抵消，源端独有的改动以反向差异出现

#### Scenario: 目标为 working tree
- **WHEN** 目标端为 working tree 且仓库存在未跟踪文件
- **THEN** 未跟踪文件以新增状态出现，已跟踪文件的未提交修改也出现在结果中

#### Scenario: 无共同祖先
- **WHEN** 两个 ref 属于无关历史
- **THEN** three-dot 模式下系统以源端 ref 自身作为比较起点，返回完整变更列表而不报错

#### Scenario: 比较两个 ref 时忽略未跟踪文件
- **WHEN** 源端与目标端都是 ref，且工作区存在未跟踪文件
- **THEN** 未跟踪文件不出现在变更列表中

### Requirement: 低关注文件归类
系统 SHALL 把锁文件、生成代码与测试文件等对主逻辑影响较小的文件标记为低关注文件，返回仍包含这些条目的完整列表，由界面层决定是否显示。判定规则 MUST 来自可配置的忽略规则（内置默认规则或用户全局配置文件），而不再固定写在代码中；规则语法与配置位置见 ignore-config 能力。

#### Scenario: 识别生成文件
- **WHEN** 变更列表包含 `go.sum`、`foo.pb.go` 或 `foo_test.go`，且使用内置默认规则
- **THEN** 这些条目带有低关注标记，且仍出现在数据层返回列表中

#### Scenario: 使用用户配置的规则
- **WHEN** 用户全局忽略配置文件存在并定义了自定义规则
- **THEN** 变更列表按用户规则标记低关注条目，而不是内置默认规则
