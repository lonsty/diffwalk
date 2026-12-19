# Tasks

## 1. CLI 与帮助文案

- [x] 1.1 修正 `cmd/diffwalk/comment.go` 的 `list` 消息数量单复数文案并更新 `cmd/diffwalk/comment_test.go`
- [x] 1.2 在 `cmd/diffwalk/main.go` 的 `usageTail` 环境变量段补充 `DIFFWALK_HOME`，测试或人工确认 `--help` 输出含该变量

## 2. 键位表生成文档与死代码

- [x] 2.1 修改 `internal/ui/keymap.go` 的 `readmeKeymapMarkdown` 评论编辑器标题说明新建/编辑与回复共用编辑器，用 `UPDATE_README=1 go test ./internal/ui -run TestReadmeKeymapUpToDate` 更新 README
- [x] 2.2 删除 `internal/store`/`internal/ui` 中无调用方的 `LastError`/`modeOf`/`Save` 包装及对应字段，更新 `internal/ui/store_test.go` 使用 `SaveMarks`

## 3. 验证

- [x] 3.1 运行 `gofmt -l .`、`go vet ./...`、`go test ./...` 并确认 README 键位测试通过

## Workflow follow-up

- 按 `solo-project-workflow` 执行 `/code-review`、修复发现并补齐回归测试，再重跑 CI。
- 归档 `polish-keymap-and-docs` 后 squash 合并到 master 并清理 worktree。
