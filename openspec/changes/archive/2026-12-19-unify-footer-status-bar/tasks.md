# Tasks

## 1. 统一底部状态栏优先级与页面声明

- [x] 1.1 `internal/ui/layout.go`：重排 `statusBarText()` 优先级为 `pendingConfirm` > `editor.confirmDiscard` > 页面 `Status` > `notice` > 页面 `Hint`（无提示返回空），移除 `reattachID`/`hasPreAttach` 硬编码分支；`scaffold()` 使用统一 `bar()` 布局并保证状态栏与 `Tail` 不溢出。验证：新增/更新单测覆盖各页面优先级、模式中 notice 优先于模式键帽提示且 3 秒后恢复。
- [x] 1.2 `internal/ui/pagespec.go`：为各页面 `Hint` 补充/统一上下文键帽提示（tree `n` 输入、diff editor/search/outdated/预挂载、确认态），确保全部通过 `keyHint`/`hintGroup` 生成；修正 diff 空闲 hint 中 `m` 说明为 `outdated`。验证：`info/` 或现有测试断言各页 hint 文本含键帽且不含旧 `reattach` 文案。

## 2. outdated 模式与预挂载提示重排

- [x] 2.1 `internal/ui/comment.go` / `internal/ui/pagespec.go`：模式状态栏改为紧凑标签 `outdated i/n · cX`（或 `pre-attach i/n · cX`）+ 键帽操作提示（`↑↓ move`、`⏎ attach`、`s skip`、`x resolve`、`d delete`、`Esc cancel`；预挂载 `⏎ attach`、`Esc cancel`）；状态栏不再拼接 `reattachSummary()` 长摘要；简化 `reattachSummary()` 为位置/ID 标签，摘要由信息卡/预览卡负责。验证：单测断言状态栏/页脚文本符合新格式、窄终端不溢出、信息卡不变。
- [x] 2.2 `internal/ui/comment.go`：`setOutdatedNotice` 等文案 `m reattach` → `m outdated`；确认态与模式 hint 优先级（`pendingConfirm` 显示确认提示）。验证：更新相关测试并断言 `reattach` 旧称不在 hint/通知中。

## 3. 文案、帮助与文档

- [x] 3.1 `internal/ui/help.go` / `cmd/diffwalk/main.go` / `README.md`：统一 `m` 为 outdated 评论处理模式描述，补充状态栏/模式键帽说明与鼠标提示，移除 `m reattach` 旧称；帮助页与 `--help` 一致。验证：`go test ./internal/ui -run TestHelp` 与 `go test ./...` 通过，文档与实现一致。
- [x] 3.2 `internal/ui/outdated_test.go` / `reattach_mouse_test.go` / `chrome_test.go` / `pagespec_test.go`：更新/补充断言覆盖统一状态栏优先级、diff 空闲/模式/预挂载/确认态 hint、notice 自动恢复、各页面声明不硬编码特判。验证：`go test ./internal/ui` 全部通过。

## 4. 集成验证

- [x] 4.1 运行 `gofmt -l .`（无输出）、`go vet ./...`、`go vet -tags preview ./...`、`go test -race ./...` 全部通过；用 `go build -tags preview` 在样例仓库验证各页面状态栏/页脚一致性、`m` 模式与预挂载提示、notice 恢复。验证：命令通过且预览行为符合 specs。
