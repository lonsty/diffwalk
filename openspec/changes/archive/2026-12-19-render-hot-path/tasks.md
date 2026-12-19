# Tasks

## 1. 页面声明预构造

- [x] 1.1 `internal/ui/pagespec.go`：把 tree、diff、picker、repoPicker、claude 五个页面的声明改为包级预构造变量，`underlyingPageSpec()` 直接返回这些值；`helpPageSpec` 使用包级 help 声明并继承底层 Right/Chips/Badge。运行 `go test ./internal/ui -run 'TestFramework|TestPageSpecChrome'` 通过。
- [x] 1.2 增加测试断言重复调用 `m.pageSpec()` 返回同一份声明（如比较函数指针或值相等），并验证当前页分发正确。

## 2. 宽度测量热路径

- [x] 2.1 `internal/ui/style.go`：`vw` 增加纯 ASCII 输入走 `widthOf` 的快速路径，含非 ASCII 回退到 `ansi.StringWidth`；新增表驱动一致性测试确保 ASCII、ANSI SGR、CJK、组合字符结果与 `ansi.StringWidth` 一致，`TestWidthOfMatchesANSI` 通过。
- [x] 2.2 运行 `go test ./internal/ui -run '^$' -bench BenchmarkTree -benchtime 300x -benchmem`，确认 allocs/op 与 ns/op 不劣化（记录前后值）。

## 3. reload 管道去重

- [x] 3.1 `internal/ui/model.go`：提取 `reloadInput` 与 `performReload`（含 ListChanged、Resolved、StatusSummary、fingerprints、store.Load、LoadComments、ComputeOutdated），`reload()` 与 `reloadCmd()` 共用；`applyReload` 共享落地逻辑。运行 `go test ./internal/ui -run 'TestReload|TestReviewed|TestOutdated|TestDiffPageRefreshes'` 通过。
- [x] 3.2 新增测试验证 reload 管道在两入口产生一致结果（如相同 input 下 files/fingerprints/outdated 一致）。

## 4. 缩放防抖与 outdated 复用

- [x] 4.1 `internal/ui/model.go` + `diff.go`：`WindowSizeMsg` 对 diff 页重渲染防抖——递增 `diffGen` 并返回 `rerenderTickMsg`（延迟 tick），过期 tick 丢弃；连续多次缩放只对最后一次尺寸调用一次 `rerenderCmd`。新增测试用 tick 消息验证只渲染一次且旧 tick 被丢弃。
- [x] 4.2 `internal/ui/diff.go` + `model.go`：reload 后刷新当前 diff 时复用 `reloadMsg.outdated`，不重复调用 `comment.ComputeOutdated`；新增测试（可用 `OnCommand` 计数或打桩）确认 reload 路径不再对 diff 刷新重复计算 outdated，openDiff/r 刷新路径仍正常计算。

## 5. 验证

- [x] 5.1 `gofmt -l .`、`go vet ./...`、`go vet -tags preview ./...`、`go test ./...` 全部通过。
- [x] 5.2 benchmark 对比确认树渲染 ns/op 与 allocs/op 改善（记录数据）。
