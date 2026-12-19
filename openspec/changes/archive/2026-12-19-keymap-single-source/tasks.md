# Tasks

## 1. 键位表

- [x] 1.1 新增 `internal/ui/keymap.go`：定义 `keyEntry` 与 `keymap` 表，覆盖现有页脚 hint、帮助页与 `--help` 的全部键位，`m` 统一称 `outdated`；新增 `TestKeymapIDsUnique` 与 `TestKeymapHintIDsResolve` 通过测试
- [x] 1.2 实现 `m.hintFor(id, desc)` / `m.hintDesc(id, desc)` 与 `ui.KeymapUsageText()`、README Markdown 表格生成函数；校验未知 ID 会 panic 且现有 ID 可解析（单元测试覆盖）

## 2. 页脚与帮助页接入

- [x] 2.1 改 `internal/ui/pagespec.go` 的 idle 与上下文 hint 闭包，改为按键位表 ID 取键帽与短说明；`go test ./internal/ui -run 'TestDiffIdleHint|TestOutdatedModeFooterHints|TestHeaderInputHint'` 通过
- [x] 2.2 改 `internal/ui/help.go` 的 `helpLines()` 按分区从键位表生成，保留现有内容断言（`TestHelpListsCommentExportAndClaudeKeys`、`TestHelpMentionsQuickBar`、`TestHelpMentionsLowAttentionAndGenerate` 通过），并断言帮助页与 `--help` 均不含 `reattach` 与含 `outdated`

## 3. --help 与 README

- [x] 3.1 改 `cmd/diffwalk/main.go` 的 `usage`：删除手写键位段，打印时拼接 `ui.KeymapUsageText()`；运行 `go run ./cmd/diffwalk --help` 观察键位段输出并确认 `m` 为 outdated
- [x] 3.2 更新 `README.md` 的 `## Keys` 段落与标记，加入 `TestReadmeKeymapUpToDate`（含 `UPDATE_README=1` 重写路径）；`go test ./internal/ui -run TestReadmeKeymapUpToDate` 通过

## 4. 验证

- [x] 4.1 运行 `gofmt -l .`、`go vet ./...`、`go vet -tags preview ./...`、`go test ./...` 全部通过，确认无未使用的 `keyHint` 旧字面量残留
