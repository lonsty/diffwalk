# Tasks

## 1. 快捷项计算、固定键位与输入态（internal/ui）

- [x] 1.1 重写 `internal/ui/quickpick.go` 的 `quickPick{key int; label; source; target; active; editing}` 与 `computeQuickPicks(repo, lastN)`：固定三项——`1` 默认基线到 working tree、`2` `HEAD~1→wt`、`3` `last n`（`HEAD~n..HEAD`，默认 n=1）；`rev-list --count HEAD` 判断历史、`AutoBase()` 缺失隐藏基线、不可用的 `last n` 保留输入入口且不带源端；按解析后的两端 commit 去重且键位不重编号；`quickEntry(key)` 按键查找；验证：更新/新增 `internal/ui/quickpick_test.go` 断言三项集合、键位 1/2/3、上标标签、历史不足与无基线隐藏、去重后键位不变
- [x] 1.2 实现 `last n` 输入态：`model` 增加 `lastN/quickEdit/quickN`，`handleKey` 优先分派 `quickNInput`（只收数字、backspace、Enter 空值按 1、校验 `n < count` 后重算并应用、Esc 取消、越界/非法写 notice 不重载）；应用后标签显示 `last <n>`；验证：测试覆盖输入 n 并应用（source/target/behind/chip 文本 `branch@hash ~3` 与 `branch@hash`）、Esc 取消、空回车默认 1、越界提示且不重载

## 2. 公共顶部区块与快捷栏视觉（internal/ui）

- [x] 2.1 `internal/ui/layout.go` 的 `scaffold` 输出标题栏 + `chromeQuickBar()` + 分隔线（`hdrH=3`），`bodyHeight` 全局减 3，`viewport.bodyLineAt` 改为 `y-3`；单仓库页面 `chromeQuickBar` 渲染快捷栏，`pageRepo` 输出 `repoContextLine()`（扫描目录与仓库数，扫描中显示 scanning）；树页主体移除快捷栏且 `treePrefixLines` 恢复为 1；验证：测试断言 tree/diff/picker/help 屏幕第 0 行为含三块的 header 且总行数恒定、repo picker 右侧为扫描摘要且无 ref 按钮、窄终端逐级回退（从右到左→整块→标题截断，chips 保留）且不换行、正文起点与鼠标映射一致
- [x] 2.2 重写 `renderQuickSegs` 与 `quickZones`（基于 `computeHeader`）：快捷按钮块位于 ref chips 左侧并以 ` │ ` 分隔，上标键帽 `Body`+bold、标签 `Dim`、固定 3 空格间隔、激活项标签 `Body`+bold（无下划线/背景）、悬停标签 `Body`、不使用青色强调色；所有宽度用 `vw()` 实测；`quickBarSegments` 渲染与命中共享；验证：测试断言三块布局、普通/激活/悬停样式、上标宽度下 `quickZones` 列区间与渲染文本一致、点击按钮触发而点击间隔不触发

## 3. tree 页触发与其他页面隔离（internal/ui）

- [x] 3.1 在 `model.handleKey` / `handleMouse` 顶层加入 `tryQuickKey` 与 `handleQuickMouse`，仅文件树页响应数字 `1`–`3` 与 Y=0 header 行按钮点击/悬停；diff、ref picker（含搜索态）、help、repo picker 不显示也不响应快捷项；验证：测试覆盖 tree 数字/点击应用、其他页面数字与 header 点击不改变范围、picker 搜索态数字进入查询、help 数字不改变范围、激活项显示
- [x] 3.2 同步受顶部新增一行影响的既有测试（hover/viewport/model 中的屏幕行号与选择行查找）并确认既有行为不变；验证：`go test ./internal/ui` 通过

## 4. 帮助与文档（internal/ui、cmd、README）

- [x] 4.1 更新 `internal/ui/help.go`（`¹ ² ³` 快捷栏与 `³` 输入）、`internal/ui/tree.go` 页脚 hint、`cmd/diffwalk/main.go` usage 与 `README.md`（共享顶部区块、三项快捷栏、`³` 的 n 输入、repo picker 摘要行）；验证：测试断言 `helpLines` 含快捷栏与上标键说明、`diffwalk --help` 含说明、README 与帮助文本一致

## 5. 集成验证

- [x] 5.1 运行 `gofmt -l .`、`go vet ./...`、`go vet -tags preview ./...`、`go test -race ./...`、`go build -trimpath ./cmd/diffwalk` 与 `-tags preview` 构建；用 `dev_preview` 验证顶部区块在 tree/diff/picker/help/repo picker 一致、`¹`/`²` 直接应用、`³` 输入 n 并应用、chip 与激活态更新、鼠标点击/hover 快捷栏；运行 `openspec validate add-ref-quick-picks --strict` 通过

## Workflow follow-up

- 完成实现后按项目流程审查、sync 并归档、合并到 master。
