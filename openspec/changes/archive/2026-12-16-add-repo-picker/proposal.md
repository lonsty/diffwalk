# Proposal

## Why

diffwalk 目前只能在 git 仓库内启动，审阅多个项目时必须反复 `cd` 进入/退出各仓库。用户常在 `~/workspace/git/` 这类聚合目录（含 `group/subgroup/repo` 层级，最多两层 group）下工作，希望一次启动就能看到该目录下所有仓库的状态并直接进入其中一个开始 diff，而不必逐个 cd。

## What Changes

- **仓库选择页面（新增）**：当启动目录不是 git 工作树时，不再报错退出，而是扫描当前目录向下最多两层 group 目录，发现所有 git 仓库，以目录树形式展示仓库，每行显示仓库名、当前分支以及类似 p10k/starship 的仓库状态（干净/修改/未跟踪/暂存/领先/落后/无提交等），用颜色区分。
- **进入与返回**：在仓库选择页面确认（Enter / 点击）选中仓库后，进入现有单仓库 diffwalk 界面（tree/diff/picker/help）；在仓库内可按返回键（如 `Esc` 或 `B`）回到仓库选择页面，各仓库的审阅进度（manifest 缓存的已读标记）保持。
- **在 git 仓库目录内启动的行为不变**：仍直接进入单仓库 diffwalk，不经过仓库选择页面。
- **仓库状态采集**：新增 git 状态读取（`status --porcelain=v2 --branch -z` 等）用于仓库列表展示，颜色在 `Theme` 中定义。
- **帮助与 README**：记录仓库选择页面的键位、行为与两种启动模式。

## Capabilities

### New Capabilities
- `repo-picker`: 在非 git 目录启动时发现并展示子目录中的 git 仓库（按 group/subgroup/repo 目录树组织），显示分支与仓库状态，支持选择进入、搜索/过滤、刷新与返回；处理无仓库、嵌套仓库、空仓库、无上游等边界。

### Modified Capabilities
- `terminal-ui`: 新增仓库选择页面作为入口页（非 git 目录启动时）；新增「返回仓库选择」键位与页面切换/布局约束；在仓库选择页面的键位与鼠标交互。
- `git-change-list`: 新增仓库发现（向下最多两层 group 目录，只把最深层的 git 仓库视为仓库，不把含子仓库的目录当作独立仓库）与仓库状态摘要（分支、修改/未跟踪/暂存/领先/落后/空仓库）的要求。

## Impact

- 代码：`cmd/diffwalk/main.go`（启动逻辑：非 git 目录转入仓库选择）、`internal/git`（仓库发现、状态摘要、`Repository.Open`）、`internal/ui`（新页面 `repo_picker`、model 路由、布局/主题/鼠标/帮助）、`internal/diff`（若需要仓库树/聚合结构）。
- 行为兼容：在 git 仓库内启动的命令、参数、键位、环境变量保持不变；非 git 目录从「报错退出」变为「进入仓库选择」。
- 无新外部依赖；继续使用 git、delta、bubbletea。
- 测试：新增临时目录树测试（仓库发现与状态）与模型级页面测试。
- 文档：README 与帮助页更新。
