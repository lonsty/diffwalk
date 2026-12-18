# Proposal

## Why

当前审阅标记的内容指纹只在启动加载（`store.Load`）时校验；重新加载变更列表（树页 `r`、`R` fetch 后、切换 ref 或比较模式）会把内存中的已审阅状态直接带入新列表，绕过了指纹校验，agent 修改已评审的文件后按 `r` 仍显示 `✓`。此外切换比较范围/模式时旧范围的已审阅标记也会被携带，diff 页重新加载当前文件同样不校验审阅状态。已审阅状态因此不能准确反映文件内容是否已变化。

## What Changes

- 重新加载变更列表（同步与异步路径）时，不再无条件带入内存中的已审阅标记：只有比较范围与模式未变、且该文件旧的内容指纹与新指纹一致时才保留已审阅；指纹变化则转为未审阅并移出已审阅集合；比较范围/模式变化时不携带旧标记（由该范围的持久化标记按指纹恢复）。
- 打开/刷新 diff 文件时计算当前文件的源/目标指纹并与记录比较：内容已变化且此前已审阅时转为未审阅并持久化，状态栏给出提示；内容未变保持已审阅。
- 审阅标记存储格式与启动时按指纹恢复的语义不变，持久化仍批量缓存指纹、单文件变更只刷新其自身指纹。

## Capabilities

### New Capabilities

（无）

### Modified Capabilities

- `review-state`: 重新加载、切换比较范围/模式及打开/刷新 diff 文件时按内容指纹重新校验已审阅标记，内容变化或范围变化时转为未审阅。

## Impact

- 代码：`internal/ui/model.go`（记录已加载比较范围键；同步 `reload` 与异步 `reloadCmd` 校验旧指纹后保留已审阅；`reloadMsg` 处理结果与失效提示）、`internal/ui/diff.go`（`loadCmd` 计算当前文件指纹并随 `diffLoadedMsg` 返回；处理已变更文件的已审阅失效）、`internal/ui/model_test.go`、`internal/ui/fingerprint_call_test.go`、新增回归测试、`README.md`。
- 持久化：`.git/diffwalk/state.json` 格式不变；不新增依赖；不改变审阅标记与评论共存和范围隔离语义。
