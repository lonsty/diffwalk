# Spec Delta

## ADDED Requirements

### Requirement: 仓库发现
系统 SHALL 提供一个仓库发现操作：给定一个起始目录，向下查找 git 仓库，最多两层 group（仓库相对起始目录深度不超过 3），遇到仓库后不再深入其内部；跳过隐藏目录与常见依赖/构建目录；返回每个仓库的绝对路径与相对起始目录的显示路径，并按路径排序。该操作 MUST 在无法访问的目录上容错，不中断扫描。

#### Scenario: 发现多层目录中的仓库
- **WHEN** 起始目录下存在 `go/iseed/.git` 与 `mine/diffwalk/.git`
- **THEN** 返回这两个仓库，且相对路径分别为 `go/iseed` 与 `mine/diffwalk`

#### Scenario: 深度上限
- **WHEN** 仓库位于起始目录之下超过两层 group 的目录
- **THEN** 该仓库不被返回

#### Scenario: 跳过依赖与隐藏目录
- **WHEN** 起始目录下有 `.cache/repo/.git` 与 `node_modules/x/.git`
- **THEN** 这些仓库不被返回

### Requirement: 仓库状态摘要读取
系统 SHALL 读取单个仓库的状态摘要，使用机器可读输出（`git status --porcelain=v2 --branch -z` 或等效命令），返回：当前分支（或 detached 标记与短 hash）、是否有可提交的工作区变更、是否有未跟踪文件、是否有暂存变更、领先与落后上游的提交数、是否尚无提交。缺少上游或没有任何提交的仓库 MUST 正常返回而不报错。

#### Scenario: 提取领先与落后
- **WHEN** 仓库当前分支有上游且 `# branch.ab +2 -1` 存在
- **THEN** 状态摘要包含 ahead=2、behind=1

#### Scenario: 无上游与空仓库
- **WHEN** 仓库尚无任何提交或当前分支无上游
- **THEN** 状态摘要正常返回（空仓库带专门标记，无上游的领先/落后为 0），读取不报错
