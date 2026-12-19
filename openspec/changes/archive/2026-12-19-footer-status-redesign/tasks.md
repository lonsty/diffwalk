# Tasks

## 1. 页面声明与徽章来源

- [x] 1.1 `internal/ui/pagespec.go`：`pageSpec` 新增 `Badge func(m model) string` 可选字段；`helpPageSpec` 继承底层 `Badge`；diff 页实现 Badge（outdated 模式返回 `outdated cX i/n`，搜索输入态返回 `search`，其他空），tree 页在 header 输入态返回 `input`；其余页面返回空。通过 `go test ./internal/ui -run TestKeymapHintIDsResolve` 及编译检查。
- [x] 1.2 改 `internal/ui/pagespec.go` 的 diff 页 `Hint` 闭包：outdated 模式不再拼接 `outdated cX i/n` 前缀（改由徽章提供），保留键帽提示；`outdated_test.go`、`comment_counts_test.go`、`reattach_mouse_test.go` 中检查 hint 含模式标签的断言改为检查 `Badge(m)` 或渲染后的 footer 行，运行相关测试通过。

## 2. 三段式状态栏布局

- [x] 2.1 `internal/ui/layout.go`：新增 `footerLayout` 纯函数（输入 width、badge、main、tail，输出渲染行；三段宽度预算、主区可裁剪、徽章与右侧位置区保留），`scaffold` 改用该函数；`statusBarText()` 优先级不变。
- [x] 2.2 徽章样式统一（如 `fg(Accent, "[label]")` 或 dim 样式，确认不破坏现有颜色断言）；运行现有 footer/status/chrome 测试通过。

## 3. 测试与文档

- [x] 3.1 新增 `internal/ui/footer_layout_test.go`：覆盖三段位置（徽章最左、tail 最右、主区居中）、临时提示/加载/错误期间徽章与 tail 保持可见、窄宽度下只裁剪主区且整行不超宽、无徽章时保持两段布局。
- [x] 3.2 更新 `openspec/specs/terminal-ui/spec.md` 中受影响的三条要求（归档时同步）；`go test ./...` 全通过；`gofmt -l .`、`go vet ./...`、`go vet -tags preview ./...` 无输出。

## 4. 验证

- [x] 4.1 用 `preview` 构建查看 tree / diff / outdated 模式的实际 footer 输出，确认徽章、主区、tail 三段清晰。
