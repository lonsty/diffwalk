# Tasks

## 1. 状态单元

- [x] 1.1 `internal/ui/model.go`：新增 `diffState`（diffPath/diffOldPath/diffFile/diffRaw/diffLines/diffPlain/diffMeta/diffLineText/diffHunks/diffOff/diffCur/diffDisplay/diffCodePos/diffFull/diffLoading/diffOpened/diffGen/clickCode）与 `searchState`（searchMode/searchQuery/searchHits/searchIdx），嵌入 `model` 并移除原平铺字段
- [x] 1.2 新增反射约束测试 `TestModelDiffStateGrouped` 断言上述字段属于内嵌状态单元而非 `model` 顶层字段

## 2. 统一模态判断

- [x] 2.1 新增 diff 页模态判断助手（`diffEditorOpen`/`diffOutdatedActive`/`diffSearching` 等），替换 `model.go`、`pagespec.go`、`layout.go`、`mouse.go`、`diff.go` 中重复的 `m.cur == pageDiff && ...` 条件
- [x] 2.2 验证所有行为测试通过且无重复条件残留（grep `m.cur == pageDiff && m.` 在判断处的出现次数减少）

## 3. 验证与收尾

- [x] 3.1 运行 `gofmt -l .`、`go vet ./...`、`go vet -tags preview ./...`、`go test ./...` 全部通过
- [x] 3.2 按流程 code-review、同步 specs、归档并 squash 合入 master 后推送清理
