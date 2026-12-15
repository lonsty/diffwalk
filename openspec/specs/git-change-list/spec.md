# git-change-list Specification

## Purpose

获取并规范化一次审阅所比较的变更集合：解析比较两端、计算 fork point、列出带状态与统计的文件，并按规则归类噪声文件。它是所有页面共享的数据来源，必须以 git 数据而非本地文件系统状态为准。

## Requirements

### Requirement: 比较范围解析
系统 SHALL 基于源端与目标端两个 ref 计算比较范围：当两端都是有效 ref 时，使用 `git merge-base` 找到分叉点并比较 `mergeBase(target)` 与目标端；当目标端为 working tree 时，将目标端与分叉点直接比较，使分叉点之后的源端提交不进入结果。当两段历史没有共同祖先时，系统 MUST 回退到源端自身作为比较起点，而不是报错终止。目标端为 working tree 时，未跟踪文件 MUST 计入变更集合（状态为新增）；比较两个 ref 时未跟踪文件 MUST 被排除。

#### Scenario: 比较两个分支
- **WHEN** 用户选择源端 `origin/master` 与目标端 `feature/x`
- **THEN** 系统先求 `origin/master` 与 `feature/x` 的 merge-base，再比较 merge-base 与 `feature/x`，`origin/master` 在分叉后新增的提交不出现在结果中

#### Scenario: 目标为 working tree
- **WHEN** 目标端为 working tree 且仓库存在未跟踪文件
- **THEN** 未跟踪文件以新增状态出现，已跟踪文件的未提交修改也出现在结果中

#### Scenario: 无共同祖先
- **WHEN** 两个 ref 属于无关历史
- **THEN** 系统以源端 ref 自身作为比较起点，返回完整变更列表而不报错

#### Scenario: 比较两个 ref 时忽略未跟踪文件
- **WHEN** 源端与目标端都是 ref，且工作区存在未跟踪文件
- **THEN** 未跟踪文件不出现在变更列表中

### Requirement: 变更状态判定
系统 SHALL 从 git 的 `diff` 状态输出中判定每个文件的状态：新增 `A`、删除 `D`、修改 `M`、重命名 `R`。状态 MUST 反映两端内容而非当前工作区的文件是否存在；重命名的文件 MUST 同时记录旧路径与新路径。二进制文件的增删行数 MUST 标记为二进制而非数字统计。路径 MUST 以 UTF-8 原样呈现（包括非 ASCII 与含空格、制表符的路径）。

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

### Requirement: 单次 git 调用获取元数据
系统 SHALL 在一次 git 调用中取得变更列表的统计与状态信息，而不是对同一范围重复调用 git 获取同类数据。解析 MUST 使用以 NUL 分隔的输出，以便安全处理任意合法路径。

#### Scenario: 同一范围只解析一次
- **WHEN** 刷新变更列表
- **THEN** 系统对同一比较范围只发起一次批量 diff 元数据调用即可得到路径、状态与增删行数

### Requirement: 噪声文件归类
系统 SHALL 把锁文件、生成代码与测试文件（由固定的文件名与后缀规则定义）标记为噪声文件，返回仍包含这些条目的完整列表，由界面层决定是否显示。

#### Scenario: 识别生成文件
- **WHEN** 变更列表包含 `go.sum` 或 `foo.pb.go`
- **THEN** 该条目带有噪声标记，且仍出现在数据层返回列表中

### Requirement: 文件 diff 获取
系统 SHALL 按指定文件与比较范围生成统一 diff 内容：默认只包含变更 hunk（前后三行上下文），请求整文件时包含完整文件；未跟踪文件 MUST 与空文件比较生成新增 diff；重命名文件 MUST 按新路径或重命名范围生成 diff。

#### Scenario: 获取变更 hunk
- **WHEN** 请求某已跟踪文件的默认 diff
- **THEN** 返回该文件在比较范围内的统一 diff，上下文为三行

#### Scenario: 获取整文件
- **WHEN** 请求某文件的整文件 diff
- **THEN** 返回包含完整文件上下文的统一 diff

#### Scenario: 未跟踪文件
- **WHEN** 请求一个未跟踪文件（目标为 working tree）的 diff
- **THEN** 返回相对空文件的新增 diff
