# Design

## Context

`go test ./... -coverprofile` 列出的 0% 覆盖函数中，经全仓搜索（含测试与文档）确认以下符号无任何引用：
- `internal/ui/comment_outdated.go`: `outdatedTargets`（已被 `outdatedAllTargets` 取代）、`reattachCurrent`、`preAttachAnchor`、`preAttachLineIndex`
- `internal/ui/comment.go`: `commentResolved`、`ansiTruncatePlain`、`toggleCommentFold`
- `internal/ui/comment_card.go`: `clipPlain`（仅调用 `ansiTruncatePlain`）
- `internal/ui/comment_editor.go`: `commentSummary`（CLI 使用独立的 `commentSummarySingle`）
- `internal/ui/quickpick.go`: `applyQuickPick`、`headerRight`
- `internal/ui/repo_picker.go`: `repoViewportCap`
- `internal/ui/picker.go`: `pickerState.offset`
- `internal/git/git.go`: `Repository.HeadShort`
- `internal/store/store.go`: `DBPath`
- `internal/claude/sessions.go`: `DefaultConfigDir`

## Goals / Non-Goals

- 目标：移除上述死代码，缩小维护面。
- 非目标：不动 0% 覆盖但有实际调用路径的函数（如 CLI `main`、`runCommentCLI`、依赖外部环境的函数）；不调整测试。

## Decisions

- 逐个删除函数体及注释；确认删除后 `go build` / `go vet` / `go test ./...` 全部通过。
- 删除 `clipPlain` 与 `ansiTruncatePlain` 时一并检查 `isWide` 等辅助函数是否仍被引用，避免留下新的死代码。

## Risks / Trade-offs

- 若未来需要恢复可从 git 历史取回；当前无外部调用方（包内未导出为主，三个导出包装仓内无引用）。
