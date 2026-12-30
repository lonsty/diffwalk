# Design

## runDebugDiff 追加段

在 `files:` 列表之后：

```go
// 只读诊断：scope key、store 状态与当前范围评论三类型计数。
if base != "" {
    baseRef := git.Ref{Branch: base}.Resolved(repo)
    headRef := git.Ref{Branch: head}.Resolved(repo)
    hb := repo.HeadBranchName()
    key, mr := store.ReviewIdentity(repo, mode, baseRef, headRef, hb)
    kind := "range"
    if mr { kind = "mr" }
    fmt.Fprintf(stdout, "scope     : %s (%s)\n", key, kind)
    if db, derr := store.Open(repo); derr == nil {
        fmt.Fprintf(stdout, "store     : %s\n", store.DBPath(repo)) // 若存在；否则用 db 自身路径或省略
        comments := db.LoadComments(key)
        outdated, known := ... // 只读推导：对 files/spec 用 comment.ComputeOutdated（需锚点 blob）
        ...
        db.Close()
    } else {
        fmt.Fprintf(stdout, "store     : unavailable: %v\n", derr)
    }
} else {
    fmt.Fprintln(stdout, "scope     : (unavailable)")
}
```

实现细节：
- `store.Open(repo)` 已有（UI 用 `NewReviewStore`；CLI 用 `store.Open`）。若担心 `Open` 首次创建 DB 文件——与 comment CLI 读命令一致，可接受。
- 评论计数：`comment.Count(byFile, outdated[path])` 汇总三类型；outdated 用 `comment.ComputeOutdated(repo, baseline, headRef, files, blobs, comments)`，`blobs` 需要 `Head`/`Base` blob：`repo.Fingerprint` 是内容指纹不是 git blob；outdated 推导需要 `AnchorBlobs`（`repo.BlobHashes`？）。若获取 blob 成本/实现复杂，退一步：debug 输出 `comments  : total N (open X, resolved Y)`，outdated 仅当能廉价计算时给出 `outdated ?`。先查 `anchorBlobsFor`（internal/ui）与 `git.Repository.Fingerprint/Blob`。
- 为保持 `runDebugDiff` 独立无 UI 依赖，只在 `cmd/diffwalk` 内实现小型 helper；如 `AnchorBlobs` 需 `git` 调用则调用 `repo.BlobHashes`（若存在）或直接使用 `comment.ComputeOutdated` 需要的 `AnchorBlobs` 构造（`Head: repo.BlobHashAt(commit,path)`）。检查 `internal/git` 可用 API 后定。

## 输出顺序与格式

- 新增段固定按 `scope`、`store`、`comments`、每文件 `  <path>  ...` 输出，路径排序用 `sort.Strings`（与 comment summary 一致）。
- `DIFFWALK_COMPARE` 在 `--compare` 缺省时生效（与 TUI/comment CLI 一致）；scope key 的 base/head 经与 `resolveRefArg` 相同语义解析（分支 → 分支 ref，tag/commit → pinned commit；head 缺省为 working tree 空 Ref），再调 `store.ReviewIdentity`；outdated 推导也用这组 scope refs。用 `LoadCommentsChecked`，失败输出 `comments  : unavailable: <err>`。
- 无评论：`comments  : 0`；store 不可用：`store     : unavailable: <err>` 且不打印 comments 行。有评论且 outdated 总数为 0 时摘要行不带 `, outdated` 后缀（`N (open X, resolved Y)`）；存在 outdated 评论时输出 `N (open X, resolved Y, outdated Z)`。每文件行始终含四项（`outdated 0` 也显示）。无 base 时 `scope     : (unavailable)` 且 store 段后输出 `comments  : (scope unavailable)`。

## 测试

`cmd/diffwalk/main_test.go` 新 `TestDebugDiffScopeAndComments`：newDebugRepo + seed comment（用 store.Open/CreateComment 写一条）→ 断言 `scope     : master...feature/x (mr)`、`store     : `、`comments  : 1 (open 1, resolved 0, outdated 0)`、`  a.txt ...`；无评论仓库 `comments  : 0`；`DIFFWALK_HOME` 指向不可创建路径时退出 0 且 `store     : unavailable`。
