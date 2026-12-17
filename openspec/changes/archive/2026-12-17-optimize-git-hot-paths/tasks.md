# Tasks

## 1. 批量内容指纹

- [x] 1.1 在 `internal/git/git.go` 增加批量指纹接口（如 `Fingerprints(rev string, paths []string) map[string]string`）：目标为 working tree 时批量 `hash-object`/存在性检查，目标为 ref 时一次 `ls-tree -r` 解析 blob ID，缺失文件记 `"missing"`；在 `internal/git/git_test.go` 增加测试，对比批量结果与单文件 `Fingerprint` 在新增/修改/删除/重命名、非 ASCII、含制表符/换行路径下一致
- [x] 1.2 在变更列表加载路径（`reload` 与 `reloadCmd`）按当前文件计算一次批量指纹快照，随 `reloadMsg` 回传给 `model`（新增 `fingerprints` 字段），并让 `ReviewStore.Load` 使用传入快照校验；`internal/ui/store_test.go` 现有用例保持通过，新增用例验证重命名文件（源端新路径缺失→`"missing"`）与既有逐文件指纹语义一致
- [x] 1.3 让 `persist`、`persistComments`、`openDiff` 自动标记、`syncReviewed` 只更新本次变化文件的指纹（固定单文件 git 调用）并复用其余缓存快照，不遍历全部已阅文件；新增用例验证已阅 N 个文件时切换单个标记的 git 调用量不随 N 增长（可用 git 调用计数注入），且 `TestReviewStoreFingerprintInvalidates`、文件变化后评论保留等既有用例不变

## 2. 异步 picker 确认

- [x] 2.1 修改 `internal/ui/picker.go` 的 `finishPick()` 关闭 picker 后返回 `m.reloadCmd()`，不再同步调用 `m.reload()`；确认回车确认与双击默认项两条路径都经过 `finishPick`
- [x] 2.2 在 `internal/ui/picker_focus_mouse_test.go`（或新增测试）验证确认后立即回到文件树、`reloading=true`、返回的命令产生带正确代号的 `reloadMsg`，且过期 `reloadMsg` 被丢弃；检查现有 picker 测试中假定 `finishPick` 同步刷新 `files` 的用例，改为通过 `Update` 运行返回的命令；运行 `go test ./internal/ui` 通过

## 3. HEAD 快照与快捷项

- [x] 3.1 增加一次 HEAD 信息快照（哈希、短哈希、当前分支、提交总数），`computeQuickPicks`、`quickNError`、`refreshQuickPicks` 改用快照，不再重复调用 `HeadBranchName`/`rev-parse HEAD`/`rev-list --count`；验证 `internal/ui/quickpick_test.go` 现有 7 组用例（集合、隐藏、去重、输入、激活态、窄屏）全部通过
- [x] 3.2 移除 `New()` 中重复的 `refreshQuickPicks` 调用（`reload()` 已刷新），确认启动行为与快捷栏渲染不变；在 `internal/git` 增加可选调用计数注入点，新增测试断言刷新一次后 HEAD 快照只查询一次，`go test ./...` 通过

## 4. 集成验证

- [x] 4.1 运行 `gofmt -l .`、`go vet ./...`、`go vet -tags preview ./...`、`go test -race ./...`，并确认 `openspec validate optimize-git-hot-paths --strict` 通过
- [x] 4.2 验证行为不变：快捷按钮 `¹²³` 结果与之前一致（dev_preview 复核）；picker 确认后的异步加载与状态栏 `reloading…` 由 `TestPickerConfirmReloadsAsync` 断言（dev_preview 会同步跑完所有命令，无法观察瞬态）；已阅切换的 git 调用量由 `TestToggleReviewMarkDoesNotScaleGitCalls` 断言（未测实际耗时）

## Workflow follow-up

- 代码评审通过后，按项目 squash 流程合并到 master。
- 执行 `openspec archive optimize-git-hot-paths --yes` 同步 specs 并归档。
