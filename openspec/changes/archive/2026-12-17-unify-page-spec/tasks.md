# Tasks

## 1. 页面声明模型（internal/ui）

- [x] 1.1 新增 `internal/ui/pagespec.go`：定义 `pageSpec{Title, Right, Quick, Hint, Tail func / fields}` 与 `func (m model) pageSpec() pageSpec`，按 `m.showHelp`/`m.cur` 返回 tree/diff/picker/repo/claude/help 各页声明；先从现有 `headerTitle()`、`headerRight()`/`titleRight()`、各 `view*` 的 `pageTitle(...)`、hint、tail 计算搬迁，保持输出逐字一致；验证：新增 `internal/ui/pagespec_test.go` 对每个页面断言 Title/Right/Hint/Tail 与重构前一致（含 tree 低关注后缀、diff editor/search 分支、help 滚动分支）
- [x] 1.2 通用快捷动作：在 `quickpick.go` 定义 `quickAction{Key, Label, Active, Run, Editable, Prefix, Default}`，把 `computeQuickPicks` 结果转为 tree 声明的动作组（基线、`HEAD~1→wt`、`last n` 可编辑），`headerMode` 泛化为按动作 key 记录输入；`quickEntry`/`applyQuickPick`/`tryQuickKey`/`handleQuickMouse`/`quickButtonAt` 改查 `m.pageSpec().Quick`，移除 `cur == pageTree` 特判；验证：迁移并跑通 `quickpick_test.go`（三动作、输入/失焦/越界、点击与间隔、窄屏回退、非 tree 不响应），新增页面动作组为空/只读断言

## 2. 框架组装改为声明驱动（internal/ui）

- [x] 2.1 `computeHeader(title)` 与 `renderHeader` 改从 `pageSpec()` 取 Right/Quick（含 help 只读规则），移除 `headerRight()`/`headerTitle()` 的 `cur` switch；`refChipZones`/`hoverChipAt` 使用同一布局；`layout.go` 的 `scaffold` 改为从 `pageSpec()` 取 hint/tail（或接受 body 并内部取声明），更新 tree/diff/picker/claude/repo/help 的 `view*` 调用点与 `ui_test.go` 中的 scaffold 调用；验证：测试断言各页 header 三块/无快捷按钮页/仓库页摘要/窄屏回退与屏幕行号不变，`go test ./internal/ui` 通过

## 3. 键盘与鼠标分派收敛（internal/ui）

- [x] 3.1 `model.go` 的 `handleKey` 与 `mouse.go` 的 `handleMouse`/`updateHover` 改由页面声明决定快捷动作分派与悬停/点击命中，瞬态输入仍走 `enterHeaderMode/leaveHeaderMode/resetTransient`；验证：新增测试断言给一个非 tree 页面声明动作组后其可按键与点击触发（或通过注入 spec 的单元测试验证框架不特判页面），原有非 tree 页面数字/点击不触发测试保持通过

## 4. 文档与集成验证

- [x] 4.1 检查 help/`--help`/README 是否需微调（行为不变则不动），运行 `gofmt -l .`、`go vet ./...`、`go vet -tags preview ./...`、`go test -race ./...`、`go build -trimpath ./cmd/diffwalk` 与 `-tags preview` 构建，并用 `dev_preview` 确认 tree 快捷按钮、各页 header/footer、窄屏回退与鼠标命中原样工作；运行 `openspec validate unify-page-spec --strict` 通过

## Workflow follow-up

- 完成实现后按项目流程审查、sync 并归档、合并到 master。
