# Proposal

## Why

审阅过程中的高频操作触发了大量同步 git 子进程：每次按空格切换已阅或首次打开文件，都会对全部已阅文件逐个重算内容指纹（每个文件 2 个 git 进程）；在 ref picker 确认选择后又会同步重载变更列表并重算全部快捷项（约 8-10 个 git 进程），阻塞输入循环。审阅文件数越多、越到后期卡顿越明显，与“每次按键只做增量工作”的性能目标相悖。

## What Changes

- 审阅标记持久化改为复用批量计算的指纹快照：指纹在变更列表加载（同步或异步）时按文件批量获取一次并缓存在模型内，标记/取消标记、打开文件自动标记与保存状态只读取缓存，不再为每个已阅文件重新启动 git 进程；指纹失效与比较范围/模式隔离语义保持不变。
- 状态恢复（启动、重载）同样使用批量指纹，不再逐文件调用 `git` 获取两端指纹。
- ref picker 确认选择（分支/提交/双击默认项）改为异步重载变更列表，与刷新键、比较模式切换走同一路径，不再在按键处理中同步执行；加载期间状态栏显示加载提示，过期结果按代号丢弃。
- 快捷项刷新合并为一次 HEAD 信息快照：一次调用取得 HEAD 哈希、短哈希、当前分支与提交总数，供三项快捷按钮的可用性与激活态计算使用；启动时不再重复刷新两次。
- 新增/调整测试覆盖：无逐文件指纹子进程、picker 确认不阻塞、快捷项计算调用次数与既有行为一致。

## Capabilities

### New Capabilities

（无）

### Modified Capabilities

- `review-state`: 审阅标记保存与恢复 MUST 使用批量获取并缓存的指纹，MUST NOT 在每次标记、取消标记或打开文件时为每个已阅文件重复启动 git 进程；指纹失效语义（内容变化、范围/模式变化）保持不变。
- `terminal-ui`: 异步刷新状态要求 MUST 覆盖 ref picker 的选择确认；确认选择 MUST 异步重载变更列表且不阻塞输入，加载状态与过期结果丢弃规则一致。
- `ref-quick-picks`: 快捷项集合与激活态刷新 MUST 复用一次 HEAD 信息快照计算，加载变更列表时 MUST NOT 为每个快捷项重复启动 git 进程；快捷项可用性、键位固定与激活态结果保持不变。

## Impact

- `internal/ui/store.go`：`ReviewStore.Load` / `Save` 的指纹来源改为传入缓存的指纹映射（或等效接口）；`internal/git/git.go`：新增批量指纹查询（如一次 `git ls-tree` / 批量对象查询），保留单文件 `Fingerprint` 作为回退或删除未用路径。
- `internal/ui/model.go`：变更列表加载结果携带或附加指纹快照；`openDiff`/`syncReviewed`/`persist` 只读快照；`New()` 去重一次 `refreshQuickPicks`。
- `internal/ui/picker.go`：`finishPick` 改走 `reloadCmd()`；双击默认项路径与 `enter` 一致。
- `internal/ui/quickpick.go`：`computeQuickPicks` 改为接受一次 HEAD 快照（哈希、短哈希、分支、提交数），减少 `rev-parse`/`rev-list` 调用。
- 测试：`internal/ui/store_test.go`、`internal/ui/quickpick_test.go`、`internal/ui/picker_focus_mouse_test.go` 及新增回归测试；不影响 CLI 参数、界面文案与持久化文件格式（`state.json` 键值不变）。
