# Tasks

## 1. 移除左侧标记列

- [x] 1.1 修改 `internal/ui/tree.go renderRow`：删除所有行共享的 `✓ `/空格前缀列，分支线后直接渲染目录/文件图标，目录与文件对齐一致；更新 `chrome_test.go` 的 `TestTreeReviewedMarker` 及行宽/鼠标映射相关断言（`viewport_test.go`、`hover_test.go`）
- [x] 1.2 更新 `README.md` 中已审阅文件的说明（不再描述行首 `✓` 标记列，改为右侧状态区）

## 2. 统一右侧状态区

- [x] 2.1 在 `internal/ui/tree.go` 实现统一右侧状态区：文件行按固定顺序渲染已审阅 `✓`、评论计数（按 `m.comments[path]` 统计，未解决优先、全已解决灰显）、低关注与差异统计，整体右对齐到 `width-1`；目录行保持 `N` 或 `reviewed/total`，不显示文件级状态；确保名称截断与窄宽度不溢出
- [x] 2.2 新增/更新测试：已审阅 `✓` 在右侧、评论计数正确、低关注（`showAll`）状态、目录行无文件状态、窄宽度（40/60 列）不溢出、行宽稳定、点击行映射不变；运行 `go test ./internal/ui -run 'TestTree|TestChrome|TestHover|TestViewport'` 通过

## 3. 文档与规范

- [x] 3.1 更新 `openspec/changes/tree-row-status-marks` 相关测试与 `README.md` 状态区说明；确认 `go test ./internal/ui` 与 `go vet ./...` 通过

## 4. 集成验证

- [x] 4.1 运行 `gofmt -l .`、`go vet ./...`、`go vet -tags preview ./...`、`go test -race ./...`，并确认 `openspec validate tree-row-status-marks --strict` 通过
- [x] 4.2 用 `dev_preview` 复核 tree 页：目录与文件更紧凑、已审阅与评论/低关注状态在右侧状态区显示正常，无溢出、无高度跳动

## Workflow follow-up

- 代码评审通过后，按项目 squash 流程合并到 master。
- 执行 `openspec archive tree-row-status-marks --yes` 同步 specs 并归档。
