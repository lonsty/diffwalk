# Tasks

## 1. 包结构搭建与迁移

- [x] 1.1 建立 `cmd/diffwalk`、`internal/git`、`internal/diff`、`internal/ui` 目录，把现有代码按职责迁入并保证 `go build ./...` 通过
- [x] 1.2 把 `internal/ui/style.go` 的主题/图标/宽度工具改为基于显式配置结构（`Theme`、`Options`）而非包级变量，验证 `go test ./...` 通过且 `DIFFWALK_THEME`/`DIFFWALK_ICONS` 行为不变
- [x] 1.3 把 `Repository` 结构体（含工作目录、remotes、命令构造、ref 解析）引入 `internal/git`，移除 `repoRoot`/`rootOnce`/`remotes` 全局变量，验证现有 `main_test.go` 迁移后不再冻结 `sync.Once`
- [x] 1.4 按页面拆分 `ui.go` 为 `model.go`/`tree.go`/`diff.go`/`picker.go`/`help.go`/`layout.go`/`mouse.go`/`render.go`，验证 `go vet ./...` 与 `gofmt -l .` 干净
- [x] 1.5 迁移 `dev_preview.go` 到新结构并在 `preview` 构建标签下验证 `go build -tags preview ./...` 通过

## 2. 数据层正确性（git-change-list）

- [x] 2.1 重写 `listChanged` 使用 `--name-status -M -z` 与 `--numstat -M -z` 解析，状态来自 git 而非 `fileExists`，并增加临时仓库测试覆盖跨 ref 删除、重命名、含制表符与中文路径、二进制文件（`go test ./internal/...` 通过）
- [x] 2.2 引入 `Status` 枚举（`A`/`D`/`M`/`R`）与 `OldPath` 字段，更新树渲染、统计与 `statOf` 等所有调用点，验证现有树与状态测试更新后通过
- [x] 2.3 修正 `fileDiff` 支持重命名范围与未跟踪文件，增加临时仓库测试验证两种路径返回预期 diff 文本
- [x] 2.4 把 `diff.BuildTree`/`Annotate`/`VisibleRows` 留在 `internal/diff`，使 `ui` 只消费值类型，验证树构建与展开测试通过

## 3. 审阅状态持久化（review-state）

- [x] 3.1 实现基于 `.git/diffwalk/state.json` 的审阅存储（范围键、指纹、原子写入、读取容错），增加测试覆盖重启恢复、指纹失效、范围变化、只读目录不报错
- [x] 3.2 在模型刷新与标记切换时接入持久化存储并保留会话内行为，验证“打开即标记 + 重启恢复”的模型级测试通过

## 4. diff 页增强（diff-viewer）

- [x] 4.1 让渲染结果保留 hunk 定位信息（`delta --hunk-header-style=raw` 或原始 diff 回退路径），实现 `[` / `]` hunk 跳转并增加边界停留测试
- [x] 4.2 实现 diff 内搜索：`/` 进入、可打印字符进查询、去 ANSI 纯文本大小写不敏感匹配、高亮当前/全部匹配、`n`/`N` 导航、`Esc` 退出并清除高亮，增加模型测试覆盖输入隔离与无匹配
- [x] 4.3 在主题中增加搜索高亮颜色（dark/light 两套），并验证行宽稳定性测试与基准不发生退化
- [x] 4.4 完善空 diff 与异步加载竞态行为测试（丢弃过期 generation），验证 `go test -race ./...` 通过

## 5. 界面与交互完善（terminal-ui）

- [x] 5.1 实现异步 `reload`（generation 防陈旧、加载状态提示、错误展示），增加模型测试验证刷新不阻塞与错误展示
- [x] 5.2 picker/树/鼠标行为保持不变并按规格补充模型级测试（模糊搜索排序、搜索模式隔离、ref chip 点击、双击、滚轮与视口同步），验证 `go test ./internal/ui -run .` 通过
- [x] 5.3 更新帮助页面与 README 中的键位、限制与设计说明（持久化、hunk 跳转、搜索、异步刷新），验证 README 描述与实际键位一致

## 6. 集成验证

- [x] 6.1 运行 `gofmt -l .`、`go vet ./...`、`go vet -tags preview ./...`、`go test -race ./...`、`go build -trimpath .` 与 preview 构建全部通过
- [x] 6.2 用 `dev_preview` 在仓库内对比重构前后的 tree/diff/picker/help 截图输出，验证框架高度、chips 与布局一致
- [x] 6.3 用 `go test -bench . -benchtime 300x` 对比 `BenchmarkTreeMove` 与 `BenchmarkTreeView`，确认分配与耗时未明显退化
