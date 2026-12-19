# Tasks

## 1. 评论领域模型：锚定侧 blob hash

- [x] 1.1 在 `internal/comment/comment.go` 的 `Comment` 增加 `Blob string`（JSON `blob,omitempty`）字段与注释；在 `internal/comment/comment_test.go` 增加 JSON 往返测试，验证 blob 字段保存与恢复、缺省字段为空。
- [x] 1.2 修改 `internal/comment/outdated.go` 的 `ComputeOutdated`：旧侧读取 `rev` 使用传入的生效基线 commit（不再固定 `source.Rev()`），并接收锚定侧 blob 映射；`c.Blob == ""` 或与当前锚定侧 blob 不一致时标记 outdated，否则再走行号与 `Quote` 校验。在 `internal/comment/outdated_test.go` 增加场景测试：quote 一致但 blob 变化→outdated；缺 blob→outdated；blob 与 quote 均一致→active；three-dot 旧侧基线读取 merge-base。
- [x] 1.3 调整 `ComputeOutdated` 调用方签名（`internal/ui/model.go`、`internal/ui/diff.go`）传入生效基线与锚定侧 blob 映射；保证 `internal/comment` 依赖测试仍通过（`go test ./internal/comment`）。

## 2. 存储：MR 身份、基线元数据与新条目结构

- [x] 2.1 在 `internal/ui/store.go` 实现审阅身份解析：按 `(mode, base ref, target ref or working tree + HEAD branch)` 生成 MR 键（`<modePrefix><base分支>...<feature分支>`），源端固定提交/detached HEAD/非分支对比较生成 range 键（解析后 commit 对）；不读取旧 `origin/master..` 等条目。在 `internal/ui/store_test.go` 新增键测试：working tree 与分支 tip 同键、切换 feature 分支不同键、two-dot/three-dot 不同键、固定提交/ detached 走 range 键。
- [x] 2.2 在 `storeFile` 增加 `Meta map[string]entryMeta`（`BaseCommit`），`ReviewStore` 加载/保存/清理逻辑按新 entryKey 读写 `Ranges`/`Comments`/`Meta`；`Save`/`SaveComments` 同步写 `Meta[key].BaseCommit`。在 `internal/ui/store_test.go` 新增测试：多个 MR 条目共存互不覆盖、基线 commit 持久化并在重启后恢复。
- [x] 2.3 在 `internal/ui/model.go` 的 `performReload` 计算生效基线 commit（two-dot 源端解析 commit；three-dot 调用 `MergeBase`），与本条目已存 `Meta.BaseCommit` 比较得出 `baseMoved`（旧/新短 hash）、更新内存记录并随 `reloadResult`/`reloadMsg` 返回。测试：基线未变不产生 moved；two-dot 源端 commit 前进产生 moved；three-dot merge-base 变化产生 moved。

## 3. 基线前进提示与重判接线

- [x] 3.1 在 `reload()` 与 `reloadMsg` 应用路径消费 `baseMoved`：变化时 `setNotice` 显示旧、新短 hash 与重新校验评论数（如 `base moved a1b2c3..d4e5f6 · 2 comments rechecked`），未变化不提示；同时保持既有“新变为 outdated”提示并存（按优先级/组合）。在 `internal/ui/` 相关测试中覆盖提示文案与无变化时不提示。
- [x] 3.2 在 `internal/ui/model.go`/`internal/ui/diff.go` 构建并缓存两侧文件 blob 快照（源/基线侧与目标侧），供评论创建、重新挂载与 `ComputeOutdated` 使用，批量接口避免逐评论启动 git；验证测试断言不新增逐文件 git 调用。

## 4. 评论创建/重新挂载写入锚定侧 blob

- [x] 4.1 修改 `internal/ui/comment.go` 的 `setComment`：新建评论取目标侧（`New>0`）或基线侧（`Old>0`）当前 blob hash 写入 `Blob`；编辑已有 active 评论保留原 `Blob`；同步更新相关测试断言（评论 JSON 含 blob）。
- [x] 4.2 修改 `internal/ui/comment_outdated.go` 的 `confirmReattachTarget`：重新挂载时按目标行锚定侧写入当前 blob hash；编辑/重挂后 ID 与 resolved 保持。测试：重新挂载后 reload 保持 active、blob 更新为新侧当前值。
- [x] 4.3 全量回归受影响的 UI 评论测试（`internal/ui/comment_*_test.go`、`outdated_*_test.go`）：因 `Comment` 新增字段导致的精确结构断言同步调整，行为断言保持。

## 5. 文档与集成验证

- [x] 5.1 更新 README 中关于评论持久化范围/模式隔离、状态文件结构及基线前进/outdated 判定的说明（含分支切换隔离、blob 校验）；确认帮助页与键位表无变化（two-dot/three-dot 保留）。
- [x] 5.2 运行 `go test ./...` 与 `go vet ./...`，确认全绿；检查 `openspec validate model-review-as-mr --strict` 通过。
