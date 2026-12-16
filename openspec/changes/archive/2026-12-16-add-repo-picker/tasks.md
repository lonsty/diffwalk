# Tasks

## 1. 仓库发现与状态读取（internal/git）

- [x] 1.1 实现 `DiscoverRepos(root string) []RepoInfo`：从 root 向下最多两层 group 目录（仓库相对路径深度 ≤3），遇到 `.git`（目录或文件）即记录并停止深入；跳过隐藏目录与 `node_modules`/`vendor`/`target`/`dist`/`build`；容错无权限目录；按路径排序。在 `internal/git` 增加临时目录树测试覆盖两层/超深/嵌套/隐藏与依赖目录/无权限目录
- [x] 1.2 实现 `StatusSummary(dir string) RepoStatus` 解析 `git status --porcelain=v2 --branch -z`：返回分支/detached 短 hash、空仓库标记、暂存/修改/未跟踪计数、ahead/behind；无上游与空仓库正常返回。增加临时仓库测试覆盖干净、修改+未跟踪、暂存、领先/落后（本地模拟分支与 upstream）、空仓库、detached HEAD

## 2. 仓库选择页面（internal/ui）

- [x] 2.1 新增 `pageRepo` 与 `repoPickerState`（发现结果树、可见行、光标、offset、缓存状态）；实现 `viewRepoPicker()` 使用现有 `scaffold` 框架且标题栏不显示 ref chip，而显示扫描目录/仓库数量概要；验证框架行数等于 `bodyHeight()` 且长行裁剪正确
- [x] 2.2 在 `Update`/`handleKey`/`handleMouse` 接入 `pageRepo`：支持上下移动、首尾跳转、目录折叠/展开（键盘与双击）、滚轮、刷新（异步重新扫描并显示 loading/错误）；补充模型测试
- [x] 2.3 渲染仓库树行：中间 group 目录节点与叶子仓库节点，仓库行显示名称、分支（detached/无提交标识）与状态摘要并按 `Theme` 新增字段着色（在 dark/light 两套主题补齐色值）；验证每行选中/未选中宽度一致，添加状态摘要渲染测试

## 3. 进入仓库与返回列表

- [x] 3.1 实现从仓库选择页确认（Enter/`l`/点击）进入仓库：用 `git.Open(path)` 构造 `Repository`，初始化单仓库模型并切换 `cur = pageTree`；`model` 记录 `fromPicker` 与起始目录；处理空仓库/加载失败（显示错误而非崩溃）；增加模型测试
- [x] 3.2 实现 `fromPicker` 为真时的返回键（选定 `Esc`，确认不与现有键冲突）返回仓库选择页面；返回时保留列表与各仓库 ReviewStore 进度；直接启动模式该键不产生返回效果；更新帮助页与 `helpLines()`

## 4. 启动入口与文档

- [x] 4.1 修改 `cmd/diffwalk/main.go`：`git.Discover()` 失败时改为进入仓库选择模式（传入 `os.Getwd()` 起始目录、主题/图标选项、`DIFFWALK_BASE` 等 base 配置），不再报错退出；`--debug-diff` 在非 git 目录下行为明确（列出发现的仓库或保持可用提示）；同步 `dev_preview.go` 支持以非仓库目录启动预览
- [x] 4.2 更新 `usage` 文本、`README.md`（两种启动模式、仓库选择页键位、状态摘要图例与颜色含义）与帮助页，验证 README 描述与实际键位/行为一致

## 5. 集成验证

- [x] 5.1 运行 `gofmt -l .`、`go vet ./...`、`go vet -tags preview ./...`、`go test -race ./...`、`go build -trimpath ./cmd/diffwalk` 与 `-tags preview` 构建全部通过
- [x] 5.2 在聚合目录（含 `group/subgroup/repo`）下用构建产物与 `dev_preview` 验证：仓库列表发现层级正确、状态颜色/摘要正确、选中进入与返回列表可用、在 git 仓库内直接启动行为不变
- [x] 5.3 用 `go test -bench . -benchtime 300x` 确认现有 `BenchmarkTreeMove`/`BenchmarkTreeView` 未明显退化

## 6. 实施中追加的修正

- [x] 6.1 仓库状态符号对齐 starship/p10k 约定（`+`/`!`/`?`/`⇡`/`⇣`），干净同步仓库不显示状态标记（不额外打勾），更新主题、帮助页、README 与测试
- [x] 6.2 修正鼠标行映射为 bubbletea 0-based 坐标并计入 prefix 状态行，更新 dev_preview 的 1-based 坐标转换与测试
- [x] 6.3 引入共享 `viewport` 抽象统一 tree / ref picker / repo picker 的可见窗口与鼠标行映射（单一真源），`viewPicker` 改为纯函数，补充点击与渲染一致性回归测试
- [x] 6.4 修复高速选择卡顿：ref picker 提交列表按分支缓存并异步加载，批量按键重复逐字符直接走状态更新且末尾仅同步一次视口，仓库树行复用缓存的子树仓库计数；补充缓存与异步测试
- [x] 6.5 按 code review 修正：返回列表时清理单仓库状态并拦截迟到异步消息；批量按键同步 picker 视口；帮助页在 repo picker 上不显示 ref chip；`wantCommit` 只在打开时应用一次；diff 页 `Esc` 返回仓库列表；状态读取失败/扫描错误有明确显示；`DiscoverRepos` 返回绝对路径并暴露根错误；rescan 清除旧 openErr；主题状态颜色互不相同；补齐对应回归测试与文档/spec 一致性
