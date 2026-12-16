# repo-picker Specification

## Purpose

在非 git 目录启动时发现并展示子目录中的 git 仓库（按 group/subgroup/repo 目录树组织），显示当前分支与类似 p10k/starship 的仓库状态，支持选择进入某个仓库、刷新与返回。

## Requirements

### Requirement: 非 git 目录进入仓库选择页面
当启动目录不是 git 工作树时，系统 SHALL 进入仓库选择页面，而不是报错退出。在 git 仓库（或其子目录）内启动时，系统 MUST 保持现有行为，直接进入单仓库 diffwalk 界面。

#### Scenario: 非 git 目录启动
- **WHEN** 用户在不是 git 仓库的目录（如 `~/workspace/git`）启动 diffwalk
- **THEN** 界面显示仓库选择页面，列出该目录下发现的仓库

#### Scenario: 在仓库内启动不受影响
- **WHEN** 用户在某个 git 仓库内启动 diffwalk
- **THEN** 直接进入该仓库的变更文件树界面，不经过仓库选择页面

### Requirement: 向下发现 git 仓库
系统 SHALL 从启动目录向下递归查找 git 仓库，目录层级最多为 `group/subgroup/repo`（最多两层 group，即仓库相对启动目录的深度不超过 3）。遇到一个 git 仓库后 MUST 不再深入其内部查找嵌套仓库。隐藏目录（以 `.` 开头）和常见的依赖/构建产物目录（`node_modules`、`vendor` 等）MUST 被跳过以保证扫描速度。无权限或读取失败的目录 MUST 被忽略而不中断扫描。

#### Scenario: 两层 group 下的仓库被发现
- **WHEN** 启动目录下有 `go/sub/repo`（含 `.git`）
- **THEN** 该仓库出现在仓库选择列表中，路径相对启动目录显示

#### Scenario: 超过两层的目录不扫描
- **WHEN** 仓库位于 `a/b/c/repo`（相对启动目录深度超过 3 的 group）
- **THEN** 该仓库不出现在列表中

#### Scenario: 不深入已发现的仓库
- **WHEN** 某仓库内部又嵌套了另一个 git 仓库
- **THEN** 只列出外层仓库，不把嵌套仓库单独列出

#### Scenario: 忽略隐藏与依赖目录
- **WHEN** 启动目录下有 `.hidden/repo` 或 `node_modules/pkg`
- **THEN** 这些目录不被扫描为仓库

### Requirement: 仓库树展示
系统 SHALL 把发现的仓库按目录层级以树形展示，包含通向仓库的中间目录节点（如 `go/`、`mine/`），目录节点可折叠/展开，仓库为叶子节点。列表 MUST 支持向上/向下移动、首尾跳转、目录折叠/展开与刷新。

#### Scenario: 中间目录分组
- **WHEN** 启动目录下有 `go/repo1` 与 `mine/diffwalk`
- **THEN** 列表显示 `go/` 和 `mine/` 目录节点，各自下面缩进显示其仓库

#### Scenario: 折叠目录
- **WHEN** 用户对 `go/` 目录节点按下折叠键
- **THEN** 其下的仓库行隐藏，光标位置仍合法

### Requirement: 仓库状态摘要与着色
系统 SHALL 为仓库列表的每个仓库显示名称、当前分支（分离 HEAD 时显示短 hash 或标记）以及类似 p10k/starship 的仓库状态摘要，至少区分：干净（无变更）、有工作区修改/删除、有未跟踪文件、有已暂存变更、领先上游提交数、落后上游提交数、尚无提交（空仓库）、detached HEAD。状态 MUST 以不同颜色区分（颜色定义在主题中）。读取状态 MUST 使用机器可读的 git 输出（如 `status --porcelain=v2 --branch -z`），不得依赖人类可读文本解析。

#### Scenario: 干净仓库
- **WHEN** 仓库没有未提交变更且与上游同步
- **THEN** 该行显示分支名与表示干净的状态（或仅显示分支），无变更数量

#### Scenario: 有未提交与未跟踪变更
- **WHEN** 仓库有修改文件与未跟踪文件
- **THEN** 该行以不同颜色显示修改状态与未跟踪状态标记

#### Scenario: 领先/落后上游
- **WHEN** 当前分支比上游领先 2 个提交、落后 1 个提交
- **THEN** 该行显示领先与落后数量（如 `⇡2 ⇣1`）并以对应颜色呈现

#### Scenario: 无上游分支
- **WHEN** 当前分支没有配置上游
- **THEN** 仓库仍可正常显示与进入，不因缺少上游报错或显示异常状态

#### Scenario: 空仓库或 detached HEAD
- **WHEN** 仓库尚无任何提交，或处于 detached HEAD
- **THEN** 列表显示对应的状态标识（如 `(no commits)`、`@` 短 hash），不崩溃

### Requirement: 进入仓库与返回列表
系统 SHALL 在仓库选择页面确认（Enter、`l` 或点击）后进入所选仓库的现有 diffwalk 界面；在该界面 MUST 提供返回仓库选择页面的操作，返回时各仓库的审阅进度（已读标记）保持。

#### Scenario: 选择并进入仓库
- **WHEN** 用户在仓库选择页面对某仓库按下 Enter
- **THEN** 进入该仓库的变更文件树，标题/路径反映该仓库，且标题栏 ref chip 等行为与直接在该仓库启动一致

#### Scenario: 返回仓库列表
- **WHEN** 用户在进入的仓库界面中触发返回操作
- **THEN** 回到仓库选择页面，列表与状态保留，之前在该仓库的审阅标记在再次进入时仍生效

#### Scenario: 无仓库可进入
- **WHEN** 启动目录下没有发现任何 git 仓库
- **THEN** 仓库选择页面显示「未发现仓库」的说明与可操作提示，而不是空白或崩溃

### Requirement: 仓库树节点图标
系统 SHALL 在仓库选择页的仓库树中为目录节点与仓库叶子节点使用各自合适的 Nerd Font 图标：目录节点 MUST 继续使用文件夹展开/折叠图标，仓库叶子节点 MUST 使用专用仓库图标而不是按路径扩展名回退到普通文件图标。当 `DIFFWALK_ICONS=0` 关闭图标时，仓库叶子节点 MUST 保持占位宽度使各行对齐且不显示 Nerd Font 字形。

#### Scenario: 仓库行使用专用仓库图标
- **WHEN** 仓库选择页渲染一个名为 `diffwalk` 的仓库叶子节点且启用图标
- **THEN** 仓库名左侧显示仓库专用图标，而不是普通文件图标或未知扩展名回退图标

#### Scenario: 关闭图标时保持对齐
- **WHEN** `DIFFWALK_ICONS=0` 时渲染仓库选择页
- **THEN** 目录与仓库行仍保持一致的缩进与列宽，不包含 Nerd Font 私有区字形
