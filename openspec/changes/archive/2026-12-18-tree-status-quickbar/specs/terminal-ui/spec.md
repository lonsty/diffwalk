# Spec Delta

## MODIFIED Requirements

### Requirement: 顶部 ref chip 显示语义
系统 SHALL 在单仓库页面的标题栏右侧显示源端与目标端两个 ref chip，并让用户可以直观判断该端指向分支最新提交、某个相对位置的历史提交，还是工作区：仅指向分支时 MUST 只显示分支名（代表该分支最新提交）；指向的提交就是该分支最新提交时 MUST 同样只显示分支名（不显示 `@hash` 与 `~N`）；指向更早的历史提交时 MUST 显示 `branch@short ~N` 形式（`~N` 为落后该分支最新提交的提交数）；目标端默认为工作区时 MUST 显示 `working tree`；目标端指向当前检出分支最新提交且工作区不干净（有暂存、未暂存或未跟踪改动）时 MUST 显示 `branch@short` 以提示改动不在比较范围内，工作区干净时 MUST 省略 hash。点击 chip 仍 MUST 打开对应端的选择器。chips 名称 MUST 使用中性主体色，chips 前方 MUST 分别带有 `s` 与 `t` 快捷键键帽显示可交互入口。

#### Scenario: 源端为分支最新提交
- **WHEN** 源端选择 `origin/main` 且未固定到历史提交
- **THEN** chip 显示 `origin/main`，不显示 commit hash 或相对位置后缀

#### Scenario: 固定到分支最新提交
- **WHEN** 源端选择 `main` 的当前最新提交（无论来自 picker 提交行还是快捷项 `HEAD`）
- **THEN** chip 显示 `main`，不显示 `@hash`、不显示 `~N`，且该端规范化为分支引用（不固定到具体提交）

#### Scenario: 目标端最新且工作区不干净
- **WHEN** 目标端指向当前检出分支最新提交且工作区有未提交或未跟踪改动
- **THEN** chip 显示 `branch@short`（不带 `~N`）

#### Scenario: 目标端最新且工作区干净
- **WHEN** 目标端指向当前检出分支最新提交且工作区干净
- **THEN** chip 显示 `branch`（不带 `@hash`）

#### Scenario: 固定到历史提交
- **WHEN** 源端固定到 `main` 上比最新提交落后 2 个提交的 `d02eb61`
- **THEN** chip 显示 `main@d02eb61 ~2`

#### Scenario: 目标端为工作区
- **WHEN** 目标端保持默认的未提交工作区
- **THEN** chip 显示 `working tree`

## ADDED Requirements

### Requirement: 文件树根行显示分支与仓库状态
系统 SHALL 在文件树页顶部仓库根行（仓库名后）显示当前分支与仓库状态摘要，复用仓库选择页的状态语义：当前分支名或分离 HEAD 的短 hash（`@short`）；暂存改动 `+N`、未暂存 `!N`、未跟踪 `?N`、领先上游 `⇡N`、落后上游 `⇣N`；干净且同步时 MUST 不显示任何计数。状态摘要 MUST 异步读取（不阻塞输入与首次渲染），在变更列表加载/重载、`R` fetch 完成后刷新；读取失败 MUST NOT 阻塞页面，且 MUST NOT 影响根行其余内容。长仓库名或状态在窄终端 MUST 被裁剪到行宽内且不换行。

#### Scenario: 干净仓库的根行
- **WHEN** 仓库工作区干净且与上游同步
- **THEN** 根行显示 `仓库名/  分支名`，不显示 `+ ! ? ⇡ ⇣` 计数

#### Scenario: 脏且分叉的根行
- **WHEN** 仓库当前分支 `main`，有 2 个未暂存改动、1 个未跟踪文件、领先上游 1、落后上游 3
- **THEN** 根行显示 `仓库名/  main  !2 ?1 ⇡1 ⇣3`

#### Scenario: 分离 HEAD
- **WHEN** 当前处于 detached HEAD
- **THEN** 根行显示短 hash 形式（如 `@1a2b3c4`）而非分支名

#### Scenario: 状态读取失败
- **WHEN** `git status` 读取失败
- **THEN** 树页面仍正常显示，根行不显示状态计数，不崩溃

#### Scenario: 窄终端裁剪
- **WHEN** 终端宽度不足以容纳仓库名与完整状态
- **THEN** 根行内容被裁剪到行宽内，不换行、不破坏框架高度

### Requirement: 文件树页 R 键异步 fetch
系统 SHALL 在文件树页提供 `R` 键触发异步 `git fetch --all`（非交互、带超时）：执行期间状态栏 MUST 显示进行中提示；成功后 MUST 刷新 HEAD 快照、根行状态摘要与快捷项，若当前对比范围解析出的 refs 因 fetch 发生变化 MUST 重新加载变更列表；失败 MUST 在状态栏显示错误且不影响当前列表；其他页面 MUST NOT 响应 `R`。普通 `r` 重载与启动 MUST NOT 触发网络访问。

#### Scenario: 按 R 触发 fetch
- **WHEN** 用户在文件树页按下 `R`
- **THEN** 异步执行 `git fetch --all`，状态栏显示执行中提示，界面保持响应；完成后根行状态与快捷项刷新，若远端基线前进则变更列表按新基线重载

#### Scenario: fetch 失败
- **WHEN** 远端不可达或没有可 fetch 的远端
- **THEN** 状态栏显示错误信息，当前变更列表与对比范围保持不变

#### Scenario: 非树页不响应
- **WHEN** 用户在 diff 页、ref picker、帮助页或仓库选择页按下 `R`
- **THEN** 不发起 fetch，沿用该页面原有行为
