# Tasks

## 1. 统一空状态居中 helper

- [x] 1.1 更新 `internal/ui/layout.go` 中 `centerLines`/`centerBlock` 注释，明确为各页空状态与空块的统一居中展示 helper；验证：现有测试通过

## 2. 各页接入统一居中

- [x] 2.1 仓库选择页与 Claude 会话页：空状态块改用 `centerBlock(..., w, bodyH)` 在正文区域水平+垂直居中；验证：空仓库/无会话页面渲染块居中
- [x] 2.2 ref picker：分支列与提交列空态改用 `centerBlock` 在各自列内居中，去掉文本前导空格（`no branches`/`no match`/`no commits`）；验证：空分支/空提交/过滤无匹配居中展示
- [x] 2.3 帮助页：键位搜索无匹配说明在 `viewHelp` 中按 `centerBlock(..., m.width, bodyH)` 居中，保持 `helpLines()` 与滚动/计数逻辑不变；验证：`TestHelpNoMatchWrapsToWidth` 通过且块居中
- [x] 2.4 diff 页：错误块与“no changes in this file”空态块的居中宽度改用 `m.width`，保证窄终端水平居中；验证：窄宽 (20/40) 下居中且行数固定
- [x] 2.5 文件树：确认当前剩余区域居中行为并更新相关注释（如有）；验证：原有空态测试通过

## 3. 测试与文档

- [x] 3.1 更新 `internal/ui/chrome_test.go` 的空态首行断言为居中断言；新增跨页面居中回归测试（宽度 20/40/100，左右 padding 差 ≤1、上下空行差 ≤1、行数与宽度不越界、无 panic）
- [x] 3.2 更新 `terminal-ui` 与 `claude-session-send` 规格 delta，并在 README/空态注释中保持与实现一致；验证：`openspec validate --strict` 通过

## 4. 审查与验证

- [x] 4.1 运行 `/code-review`（low）并修复发现的问题及补充回归测试
- [x] 4.2 运行 CI 检查：`gofmt -l .`、`go vet ./...`、`go vet -tags preview ./...`、`go test ./...`、`go build ./cmd/diffwalk`、`go build -tags preview .`
- [x] 4.3 归档 change：`openspec archive center-empty-states --yes`，`openspec validate --specs`
