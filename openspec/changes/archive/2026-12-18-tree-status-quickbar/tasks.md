# Tasks

## 1. 仓库状态缓存与根行显示

- [x] 1.1 `internal/ui/model.go`：`model` 增加 `status git.RepoStatus`；`reload()` 与 `reloadCmd()` 取得 `git.StatusSummary(repo.Dir)` 并放入 `reloadMsg.status`（`Err` 时不覆盖为可用计数），应用后写入 `m.status`；验证 `go build ./...` 通过。
- [x] 1.2 `internal/ui/tree.go`：`viewTree` 根行改为仓库名（`bold Body` + `Dim "/"`）+ `"  "` + `repoBranchLabel(status)` + 非空 `repoStatusSegments(status)`；干净同步时只有分支名；超宽用 `clip`/裁剪到行宽，不换行；验证 `go test ./internal/ui -run 'TestTreeRoot|TestHeader'` 通过。
- [x] 1.3 测试（`internal/ui/chrome_test.go`）：干净仓库只显示 `仓库名/  分支`；脏且分叉的 `RepoStatus` 显示 `!2 ?1 ⇡1 ⇣3`；detached 显示 `@short`；`Err` 时不显示计数且页面正常；窄宽度行宽等于终端宽。验证 `go test ./internal/ui -run TestTreeStatus` 通过。

## 2. R 键异步 fetch

- [x] 2.1 `internal/git/git.go`：新增 `FetchAll(timeout time.Duration) error`（`exec.CommandContext` + `fetch --all`，`GIT_TERMINAL_PROMPT=0`、`GIT_SSH_COMMAND` 未设时追加 `-o BatchMode=yes`，超时返回错误，调用 `OnCommand`）；补 `internal/git/git_test.go` 测试：本地 bare remote 推送后 fetch 更新 `origin/<branch>`、无远端/不可达返回错误、超时路径（或短超时）；验证 `go test ./internal/git` 通过。
- [x] 2.2 `internal/ui/model.go` / `tree.go` / `pagespec.go`：`model` 增加 `fetching bool`、`fetchErr string`、`fetchGen int`；tree `updateTree` 增加 `case "R"` 触发 `fetchCmd()`，成功 `fetchMsg` 刷新 `head`/快捷项/`status`，比较 fetch 前后 source/target 的 `canonicalRev` 变化则 `reloadCmd()`，失败写 `fetchErr`；`r` 重载清 `fetchErr`；`treePageSpec().Status` 增加 `fetching…` 与 `fetch failed: ...`；验证 `go build ./...`、`go vet ./...` 通过。
- [x] 2.3 测试（`internal/ui/quickpick_test.go` 或 `chrome_test.go`）：`R` 在 tree 返回命令并置 `fetching`，成功 `fetchMsg` 清状态并刷新；失败显示错误且列表不变；`r` 清 `fetchErr`；在 diff/picker/help 页按 `R` 不触发 fetch；验证 `go test ./internal/ui` 通过。

## 3. 快捷栏精简为 `¹ ²` 与 `last n` 编辑态/双击

- [x] 3.1 `internal/ui/quickpick.go`：`quickLastN = 2`（移除 `quickHead1WT`）；`computeQuickPicks` 移除 `HEAD~1→wt`，`²` 的 target 用当前分支引用（detached 退回提交）并 `Resolved`；键位 `3` 不再响应；更新现有快捷项测试的期望标签与键位；验证 `go build ./...` 通过。
- [x] 3.2 `internal/ui/quickpick.go`：`model` 增加 `quickNSelected bool`；`enterHeaderMode` 初值取 `m.lastN` 且 `quickNSelected=true`；`handleQuickNKey` 首键覆盖/后续追加、退格清空显示占位默认、Enter 空输入用默认；`quickBarSegments`/`renderQuickSegs` 按主题渲染选中背景块（`bgc(SelBg, val)`）和未输入时的弱化默认占位，去掉 `▏`，宽度仍按纯文本计算；验证 `go test ./internal/ui -run TestQuick` 通过。
- [x] 3.3 双击：`model` 增加 `quickClickKey int`、`quickClickAt int64`（`resetTransient` 清零）；`handleQuickMouse` 对同一按钮 400ms 内二次按下时 `leaveHeaderMode()` 并以当前 `m.lastN` 调 `runLastN` 直接应用；新增测试：编辑态显示选中值、首键覆盖、追加、退格占位、双击 `²` 直接应用当前值且不进编辑态；验证 `go test ./internal/ui -run TestQuick` 通过。
- [x] 3.4 文档：`internal/ui/help.go`、`internal/ui/pagespec.go` 提示、`cmd/diffwalk/main.go` usage、`README.md` 改为 `¹ ²` 与 `² last n`（编辑态覆盖、双击直接应用、`R` fetch）；验证 `go test ./internal/ui -run TestHelp` 通过。

## 4. ref chip 最新提交语义与规范化

- [x] 4.1 `internal/git/git.go`：`Ref` 增加 `AtTip bool`；`Resolved` 在 `Commit!="" && Branch!=""` 时判断提交是否分支最新（先比较 `rev-parse branch` 与 Commit，相等即 AtTip；否则走原 merge-base/rev-list 逻辑，count==0 也置 AtTip）；补 `internal/git/git_test.go` 测试 tip 与非 tip 的 `AtTip/Behind`；验证 `go test ./internal/git` 通过。
- [x] 4.2 `internal/ui/picker.go`：确认 commit 行（键盘 Enter/双击）时若该提交是分支最新则规范化为分支引用（丢弃 Commit）；新增 `normalizePick` 并在 `applyPendingCommit` 等路径使用；测试 picker 确认 tip 后 `m.source`/`m.target` 无 Commit。
- [x] 4.3 `internal/ui/layout.go`：`refChipParts` 按 D4 规则显示：tip 只显示分支名；历史提交 `branch@short ~N`；目标端为当前分支且工作区不脏时分支名、脏时 `branch@short`（用 `m.head.Short`）；detached 短 hash；`working tree` 不变；更新 `ui_test.go` 的 chip 场景与 `quickpick_test.go` 场景；验证 `go test ./internal/ui` 通过。

## 5. 集成验证

- [x] 5.1 运行 `gofmt -l .`（无输出）、`go vet ./...`、`go vet -tags preview ./...`、`go test -race ./...` 全部通过。
- [x] 5.2 用 `go run -tags preview .` 在样例仓库渲染 tree 确认根行 `repo/  branch  !? ⇡⇣`、快捷栏 `¹`/`² last 1`、无 `³` 与 `HEAD~1→wt`；验证 `openspec validate tree-status-quickbar --strict` 通过。
