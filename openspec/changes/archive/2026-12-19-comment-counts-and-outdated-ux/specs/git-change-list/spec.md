# Spec Delta

## MODIFIED Requirements

### Requirement: 比较范围解析
系统 SHALL 支持两种比较模式并默认使用 two-dot：two-dot 直接比较源端与目标端（即 `git diff source target`；目标端为 working tree 时比较源端与工作区）；three-dot 先用 `git merge-base` 找到分叉点，再比较分叉点与目标端，使分叉点之后的源端提交不进入结果。当两段历史没有共同祖先时，系统 MUST 在 three-dot 模式下回退到源端自身作为比较起点，而不是报错终止。目标端为 working tree 时，未跟踪文件 MUST 计入变更集合且状态为未跟踪 `Untracked`（显示 `?`）；比较两个 ref 时未跟踪文件 MUST 被排除。比较模式 MUST 可通过启动参数、环境变量或界面快捷键选择。

#### Scenario: 比较两个分支
- **WHEN** 用户选择源端 `origin/master` 与目标端 `feature/x` 并处于 three-dot 模式
- **THEN** 系统先求 `origin/master` 与 `feature/x` 的 merge-base，再比较 merge-base 与 `feature/x`，`origin/master` 在分叉后新增的提交不出现在结果中

#### Scenario: 默认 two-dot 直接比较
- **WHEN** 用户以默认模式选择源端 `source` 与目标端 `target`
- **THEN** 系统直接比较 `source` 与 `target`，两端内容相同的文件相互抵消，源端独有的改动以反向差异出现

#### Scenario: 目标为 working tree
- **WHEN** 目标端为 working tree 且仓库存在未跟踪文件
- **THEN** 未跟踪文件以 `Untracked`（显示 `?`）状态出现，已跟踪文件的未提交修改也出现在结果中

#### Scenario: 无共同祖先
- **WHEN** 两个 ref 属于无关历史
- **THEN** three-dot 模式下系统以源端 ref 自身作为比较起点，返回完整变更列表而不报错

#### Scenario: 比较两个 ref 时忽略未跟踪文件
- **WHEN** 源端与目标端都是 ref，且工作区存在未跟踪文件
- **THEN** 未跟踪文件不出现在变更列表中

### Requirement: 变更状态判定
系统 SHALL 从 git 的 `diff` 状态输出与未跟踪文件列表中判定每个文件的状态：新增 `A`、修改 `M`、删除 `D`、重命名 `R`、未跟踪 `?`（`Untracked`，仅目标为 working tree 时存在）。状态 MUST 反映两端内容而非当前工作区的文件是否存在；未跟踪文件 MUST NOT 与已跟踪新增 `A` 混同；重命名的文件 MUST 同时记录旧路径与新路径。二进制文件的增删行数 MUST 标记为二进制而非数字统计。路径 MUST 以 UTF-8 原样呈现（包括非 ASCII 与含空格、制表符的路径）。

#### Scenario: 目标 ref 中已删除的文件
- **WHEN** 比较两个 ref，某文件在目标 ref 中不存在
- **THEN** 其状态为 `D`，即使该文件仍存在于当前工作区

#### Scenario: 重命名文件
- **WHEN** 目标相对源端重命名了某文件
- **THEN** 该条目状态为 `R` 并携带旧路径，列表中只出现一条记录而不是一条删除加一条新增

#### Scenario: 非 ASCII 与特殊字符路径
- **WHEN** 仓库包含中文路径或含制表符的路径
- **THEN** 路径以原样 UTF-8 输出，解析不因路径中的分隔符而错列

#### Scenario: 二进制文件
- **WHEN** 变更包含二进制文件
- **THEN** 该条目被标记为二进制，不显示增删行数

#### Scenario: 未跟踪文件独立状态
- **WHEN** 目标为 working tree 且存在未跟踪文件，同时另有已跟踪新增文件
- **THEN** 未跟踪文件状态为 `?`（`Untracked`），已跟踪新增文件状态为 `A`，两者不同
