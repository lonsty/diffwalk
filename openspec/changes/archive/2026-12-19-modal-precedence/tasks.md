# Tasks

## 1. 模态解析器

- [x] 1.1 `internal/ui/modal.go`：新增 `modalKind` 枚举与 `activeModal()`、`pointerModal()`，优先级顺序为编辑器 > 确认 > outdated > 帮助 > header；`go build ./...` 通过。
- [x] 1.2 单元测试覆盖每个模态的解析结果（构造同时满足多个条件的 model，断言只返回最高优先级）。

## 2. 分发改造

- [x] 2.1 `internal/ui/model.go`：从 `handleKey` 提取 `handleConfirmKey(k)` 与 `handleOutdatedKey(k)`（逐行保持现有逻辑），`handleKey` 改为 `switch m.activeModal()` 分发；`go test ./internal/ui -run 'TestConfirm|TestOutdated|TestReattach|TestHeaderInput|TestCommentKey' -count=1` 通过。
- [x] 2.2 `update()` 的 `tea.MouseMsg` 分支改为 `switch m.pointerModal()`；运行鼠标相关测试（`TestMouse|TestPreAttach|TestHover|TestPickerFocusMouse`）通过。

## 3. 测试与验证

- [x] 3.1 新增 `internal/ui/modal_precedence_test.go`：覆盖确认键取消不触发页面键、outdated 模式拦截 `i/z` 与 Esc 回退、帮助覆盖层、header 未消费键下传、编辑器打开时鼠标不触达 header、pointerModal 在编辑器/outdated 下阻止页面鼠标。
- [x] 3.2 `gofmt -l .`、`go vet ./...`、`go vet -tags preview ./...`、`go test ./...` 全部通过。
