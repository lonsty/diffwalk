# Tasks

## 1. 状态单元

- [x] 1.1 `internal/ui/model.go`：新增 `commentState`（comments/outdatedComments/foldedComments/nextCommentID/clipOut/commentsDir/exported）与 `outdatedState`（reattachID/hasPreAttach/preAttachOld/preAttachNew），嵌入 `model` 并移除原平铺字段；确认测试中的字段访问因提升而无需修改
- [x] 1.2 新增反射约束测试（如 `TestModelFeatureStateGrouped`）断言上述字段属于内嵌状态单元而非 `model` 顶层字段

## 2. 按 feature 拆分文件

- [x] 2.1 `internal/ui/comment.go` 拆分：保留存取/查找/计数/折叠状态（含 `commentFolded`、`toggleCommentFold*` 等从 `diff.go` 移入）；编辑器代码（`commentEditor`、键处理、内联渲染、保存/取消、光标行计算）移到 `comment_editor.go`
- [x] 2.2 outdated 模式代码（目标列表、启动、`updateReattachKey`、预挂载、信息卡/预览卡、`finishOutdatedAction`、`confirmReattachTarget` 及 `pagespec.go` 的 `handleReattachMouse`）移到 `comment_outdated.go`
- [x] 2.3 导出代码（`exportComments`、`exportText`、`exportableComments`、`skippedCommentCounts`、`noActiveNotice`、`commentsCopyPath`、`writeCommentsCopy`、`clipboardSequence`）移到 `comment_export.go`
- [x] 2.4 卡片渲染代码（`commentCardRows`、`commentContentWidth`、`wrapCommentLines`、`commentBoxTop/Bottom/Row`、`dashedBox*`、`renderPreAttachRow`、`renderCommentCardRow`、`clipPlain` 等从 `diff.go` 移入）移到 `comment_card.go`

## 3. 验证与收尾

- [x] 3.1 运行 `gofmt -l .`、`go vet ./...`、`go vet -tags preview ./...`、`go test ./...` 全部通过且无用户可见行为变化
- [x] 3.2 按流程 code-review、同步 specs、归档并 squash 合入 master 后推送清理
