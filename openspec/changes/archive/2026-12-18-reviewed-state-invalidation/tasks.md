# Tasks

## 1. 范围键与重载指纹校验

- [x] 1.1 `internal/ui/model.go`：model 新增 `rangeScope string`（或记录加载时的 rangeKey）；在 `reload()` 与 `reloadCmd()` 完成时更新为结果 range 的 `rangeKey(mode, source, target)`；验证：`go test ./internal/ui` 现有测试仍通过。验证：`go test ./internal/ui -run 'TestAsyncReload|TestOpenDiffMarksReviewed'`。
- [x] 1.2 `internal/ui/model.go`：`reload()` 同步路径改为不再无条件带入 `m.files` 的 `Reviewed`：先记录旧 `rangeScope` 与旧 `m.fingerprints`，计算新 `fps` 后仅当范围键一致且旧指纹 == 新指纹（且非空）时保留旧已审阅；否则丢弃；再叠加 `store.Load`。验证：新增单测“修改已审阅文件后 `Reload()` 转为未审阅、未修改保持、切换范围不带入”。
- [x] 1.3 `internal/ui/model.go`：`reloadCmd()` 发起时快照 `oldReviewed`、`oldFps`（仅这些已审阅路径的指纹）与 `oldScope`；在 goroutine 结果里按同样规则过滤 `oldReviewed` 后与 `store.Load` 合并；`reloadMsg` 处理时 `m.rangeScope` 更新。验证：新增 `r` 重载测试：已改文件变未审阅、未改保持、切换 compare/target 后不带入旧标记；`go test ./internal/ui -run TestAsyncReload`。

## 2. diff 页加载/刷新指纹校验

- [x] 2.1 `internal/ui/diff.go` / `internal/ui/model.go`：`loadCmd` 在 goroutine 中计算该文件指纹并随 `diffLoadedMsg` 返回（新增 `fingerprint string` 字段）；`openDiff` 不再在加载前立即把未审阅文件标为已审阅，改为在 `diffLoadedMsg` 应用后处理：指纹与旧记录不一致且此前已审阅 → 保持/转为未审阅并提示失效；一致或新文件 → 标记已审阅；通过统一 helper 更新 `m.files`、tree 节点与 `m.fingerprints[path]` 并持久化。验证：`TestOpenDiffMarksReviewedAndPersists` 通过。
- [x] 2.2 `internal/ui/diff.go` / `internal/ui/model.go`：diff 页 `r` 刷新当前文件时，若指纹变化且文件此前已审阅 → 转为未审阅、更新指纹并持久化、状态栏提示（含文件名/“review invalidated”）；若未变保持已审阅。验证：新增测试断言 `r` 后 `Reviewed=false`、`m.fingerprints[path]` 更新、状态栏含失效提示；未改文件刷新仍 Reviewed。

## 3. 测试与文档

- [x] 3.1 补充回归测试：修改已审阅文件后 `r`/`Reload`/`openDiff`/diff 页 `r` 的失效与提示、未修改文件保持、切换 ref/mode 不携带、切换模式切回原范围按持久化恢复。验证：`go test ./internal/ui -run 'TestReviewed'` 全部通过。
- [x] 3.2 `README.md` 审阅状态章节补充说明：文件内容变化后重新加载/刷新会转为未审阅。验证：文档描述与测试行为一致。
- [x] 3.3 运行 `gofmt -l .`（无输出）、`go vet ./...`、`go vet -tags preview ./...`、`go test -race ./...` 全部通过，并用 `go run -tags preview .` 在样例仓库验证修改已审阅文件后 `r` 失效与提示。验证：全部命令通过。

## Workflow follow-up

- Archive the change after review passes and sync specs.
