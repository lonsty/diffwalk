# Proposal: 新增 diffwalk doctor 环境体检子命令

## Why

diffwalk 依赖若干外部环境：git（必需）、delta（可选，diff 呈现）、`$XDG_CONFIG_HOME/diffwalk/ignore` 配置、全局 SQLite 数据库、Claude 会话注册目录等。出问题时用户难以快速定位（例如"为什么 diff 不是彩色"、"配置在哪"、"数据库能否读"）。成熟工具（brew doctor、flutter doctor、gh auth status）提供 `doctor` 子命令做只读体检并以退出码表达严重问题。

## What Changes

- 新子命令 `diffwalk doctor [--json]`：
  - 只读检查并按固定顺序输出每项 `name  status  detail`（文本）或 `{checks:[{name,status,detail}], ok: bool}`（`--json`）：
    1. `version`：diffwalk 版本；
    2. `git`：`git --version` 是否可用（缺失 = fail）；
    3. `delta`：`delta --version` 是否可用（缺失 = warn，说明会回退到原始 unified diff）；
    4. `repo`：当前目录是否在 git work tree 内（不在 = warn，TUI 会用仓库选择器）与仓库根/分支；
    5. `ignore`：ignore 配置路径、是否存在/可读（存在但不可读 = fail；使用内置默认 = ok 并注明 defaults）；
    6. `store`：数据库路径与状态（不存在 = ok "not created yet"；存在但无法只读打开 = fail；可读 = ok 并给出 scope 数? 需要 repo；简化：可读/不可读 + 文件大小？给出表存在/无 repo）；
    7. `claude`：Claude 会话目录（`$CLAUDE_CONFIG_DIR` 或 `~/.claude`）是否存在与发现目录；
    8. `env`：`NO_COLOR`/`DIFFWALK_THEME`/`DIFFWALK_COMPARE`/`DIFFWALK_HOME` 等环境变量是否设置了非默认值（仅信息 ok/warn）。
  - 退出码：存在 fail 项 → 1，否则 0；`--json` 同样。未知标志/位置参数退出 2；`help` 退出 0。
  - 纯只读：不创建数据库/目录，不运行写 git 命令。
- `cmd/diffwalk/main.go` 分派 `doctor`；usageHead 加一行；README 新增 `## Doctor` 小节。
- 测试 `cmd/diffwalk/doctor_test.go`：文本/JSON 字段与顺序、git 缺失 fail（用 PATH 注入空目录模拟）、无 delta warn、非仓库 warn、ignore 不可读 fail、fresh home store ok 不建库、退出码、参数错误、只读。

## Assumptions

- 检查顺序固定，便于脚本和快照测试；每项 status 取值 `ok`/`warn`/`fail`。
- 检查尽量无副作用：不 `git fetch`、不写配置、不打开可写 DB（用 `store.OpenReadOnly`）。
- `doctor` 不启动 TUI，在 TUI 分发前处理。
