# Proposal

## Why

diffwalk 已经能完成核心工作，但当前代码全部是同一个 `main` 包里的单层文件，功能层的几个关键判断依赖工作区文件系统而不是 git 数据，测试只覆盖纯函数，且有 README 中明确列出的体验缺口（审阅状态不持久、diff 内无法搜索与跳转 hunk、重命名被拆成删除加新增）。继续在单层结构上叠加功能会让改动越来越难以验证，因此需要一次以可测试性、职责分离和行为正确性为目标的重构，同时补齐这些缺口。

## What Changes

### 代码结构重构（Go 最佳实践）
- 把单一 `main` 包拆分为可独立测试的包：领域模型与变更列表（`internal/diff`）、git 命令访问（`internal/git`）、TUI 模型与视图（`internal/ui`）、主题与渲染工具（`internal/ui/style`）、进程入口（`cmd/diffwalk`）。
- 把分散的全局状态（`repoRoot`/`rootOnce`、`remotes`、`theme`、`useIcons`、`version`）改为显式依赖注入（repository 句柄、配置结构），使测试无需冻结 `sync.Once` 或写死全局变量。
- 统一接口与命名：小接口定义在使用方一侧（如 `gitRunner`），导出标识符只出现在确实需要跨包使用的地方，方法命名遵循 Go 惯例（`Get*` 前缀去除、接收者命名一致、错误信息小写且不含标点）。
- 拆分超长文件（`ui.go` 1863 行）：按页面（tree / diff / picker / help / mouse / layout）拆分，每个文件只负责一个页面或一类交互。

### 功能与缺陷修复
- **修复跨 ref 比较时的 A/D 状态判定**：`IsNew` / `IsDeleted` 改由 `git diff --name-status` 判定，不再用工作区 `os.Stat` 推断。目标为 branch/commit 时删除/新增状态正确。
- **支持重命名检测**：去掉 `--no-renames`，`FileEntry` 增加 `OldPath` 与 `R` 状态；树中显示新路径，diff 使用重命名范围渲染。
- **减少冗余 git 调用**：`listChanged` 将 `numstat` 与 `name-status` 合并为单次调用（`-z` 解析安全处理含 tab/换行的路径）。
- **审阅状态持久化**：按 source/target 范围 + 文件路径 + 内容指纹记录到 git 目录下的状态文件，重启后恢复；文件内容变化后标记自动失效。
- **diff 内 hunk 跳转**：`]` / `[` 跳到下一个 / 上一个 hunk（基于 delta 渲染后的 hunk 标记或原始 diff 的 `@@` 行，按 delta 行号映射定位）。
- **diff 内搜索**：`/` 进入搜索，输入实时高亮匹配并跳转到首个匹配，`n` / `N` 在匹配间移动，`Esc` 退出搜索；搜索仅在小写化后的纯文本（去 ANSI）上匹配。
- **reload 异步化**：`r` 重新加载改走 `tea.Cmd`，带 generation 防陈旧结果，加载期间有状态提示。

### 测试与质量
- 为 git 数据层增加基于临时仓库的测试（含重命名、跨 ref 删除/新增、含 tab 的路径、无共同祖先）。
- 为持久化、搜索、hunk 跳转、鼠标与 picker 交互增加模型级测试；视图相关测试不依赖真实终端。
- 保持现有基准与性能约束（渲染行宽稳定、增量宽度累积）。

## Capabilities

### New Capabilities
- `git-change-list`: 变更列表的数据获取、比较范围（merge-base、工作区/ref）、状态 A/M/D/R、二进制与未跟踪文件、过滤噪声文件。
- `review-state`: 每个文件的审阅标记、切换与持久化规则（范围键、内容指纹失效）。
- `diff-viewer`: 单文件 diff 的加载、delta 渲染、滚动、hunk 跳转、搜索高亮与导航。
- `terminal-ui`: 四页框架（tree / diff / picker / help）、整体布局不跳动、键位、鼠标与刷新行为。

### Modified Capabilities
（无：项目原先没有 OpenSpec 规格。）

## Impact

- 受影响代码：`main.go`、`ui.go`、`style.go`、`app.go`、`dev_preview.go` 及测试，重构为 `cmd/diffwalk` + `internal/{git,diff,ui}`。
- CLI 行为与键位保持向后兼容；新增键位 `]` `[`、diff 内 `/` `n` `N`，审阅状态文件写入 `.git/diffwalk/`。
- 无新外部依赖（继续使用 bubbletea、delta、git）。
- `README.md` 限制与设计说明需同步更新；CI 命令保持不变。
