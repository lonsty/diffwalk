# Tasks

## 1. diff 页 `n`/`N` 只做搜索跳转

- [x] 1.1 修改 `internal/ui/diff.go` `updateDiff`：`case "n"` 仅在有搜索查询且有匹配时 `jumpMatch(1)`，否则 no-op；`case "N"` 同理 `jumpMatch(-1)`；把文件切换拆为独立的 `case "J"`（`gotoAdjacentFile(1)`）与 `case "K"`（`gotoAdjacentFile(-1)`）。在 `ui_test.go` 更新 `TestSearchNavigationAndExit` 并新增断言：无搜索时按 `n`/`N` 不改变 `diffPath`；`J`/`K` 仍能切到相邻文件；搜索态下 `n`/`N` 仍跳匹配
- [x] 1.2 更新文档与帮助中 `n`/`N` 的描述（`internal/ui/help.go`、`cmd/diffwalk/main.go`、`README.md`）：`n N` = next/previous search match，`J K` = next/previous file；运行 `go test ./internal/ui -run 'TestSearch'` 通过

## 2. 统一确认态与 `d` 删除评论确认

- [x] 2.1 在 `internal/ui/model.go` 增加 `confirmKind` 与 `pendingConfirm` 字段；`statusBarText()` 在确认态时返回确认提示；`handleKey` 在确认态下消费任意键：确认键执行动作并清状态，其他键取消并提示取消（`ctrl+c` 仍退出）；`resetTransient()` 与鼠标/页面切换路径清零确认态；`noticeExpiredMsg` 不影响确认提示。在 `diff.go` 把 `d` 改为：无评论时提示 `no comment on this line`，有评论时首次进入确认态、第二次删除；新增/更新 `editor_test.go`/`status_test.go` 测试：首次 `d` 不删除并显示确认提示、再次 `d` 删除、其他键取消且评论保留、切换页面/打开帮助后确认态清除
- [x] 2.2 更新帮助（`help.go`）、`--help`（`cmd/diffwalk/main.go`）与 `README.md` 中 `d` 的说明为需按两次确认；运行 `go test ./internal/ui -run 'Test.*Delete|Test.*Confirm|TestStatus'` 通过

## 3. `i` 生成忽略配置确认

- [x] 3.1 在 `internal/ui/tree.go` 把 `i` 改为进入确认态（复用 2.1 的 `confirmIgnoreConfig`），第二次 `i` 才调用 `generateIgnoreConfig()`；其他键取消并提示 `ignore generation cancelled`；更新 `ignore_ui_test.go` 中 `TestGenerateIgnoreConfigOnDemand`/`TestGenerateIgnoreConfigError` 为两次按键，并新增取消路径测试（按 `i` 后按 `j`/`esc` 不创建文件且提示取消，随后按键正常处理）
- [x] 3.2 更新帮助/`--help`/`README.md`（及 `tree.go` 空树提示）中 `i` 的说明为需按两次确认；运行 `go test ./internal/ui -run 'TestGenerateIgnore|TestHelpMentions|TestTree'` 通过

## 4. 集成验证

- [x] 4.1 运行 `gofmt -l .`、`go vet ./...`、`go vet -tags preview ./...`、`go test -race ./...`，并确认 `openspec validate keymap-consistency --strict` 通过
- [x] 4.2 用 `dev_preview` 复核 diff 页 `d` 确认提示、tree 页 `i` 确认提示与取消提示在状态栏的显示，确认无高度跳动、无布局破坏

## Workflow follow-up

- 代码评审通过后，按项目 squash 流程合并到 master。
- 执行 `openspec archive keymap-consistency --yes` 同步 specs 并归档。
