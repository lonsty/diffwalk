# Proposal: comment 只读子命令改用只读打开存储（不创建数据库）

## Why

`diffwalk mark list`、`diffwalk comment review` 与 `diffwalk doctor` 已改为只读打开（`store.OpenReadOnly`，DB 不存在时按空数据处理、不创建目录/文件）。但其余只读评论子命令 `comment list`、`export`、`summary`、`show`、`sessions`、`scopes` 仍走 `openRepoDB` → `store.Open`：在一个全新的 `DIFFWALK_HOME` 上运行 `diffwalk comment list` 或 `comment summary` 会凭空创建 `DIFFWALK_HOME` 与 `diffwalk.db`（还写入 repos/scopes 行）。这与"只读命令不应修改存储"的直觉不符，也和 mark/review 不一致；而且测试/CI 里想只读查询时会被副作用污染。

## What Changes

- `commentCLI.openRepoDB` 拆分为：
  - `openRepoDB()` 保持写打开（`store.Open`，供所有写命令 read-modify-write 与需要最新数据的事务）；
  - 新增 `openRepoDBReadOnly()`：`discoverIn` + `store.OpenReadOnly(repo)`；若 `store.OpenReadOnly` 返回 `(nil, nil)`（文件不存在），返回一个 `nil` db 句柄（各读取函数已对 nil 安全：`LoadComments`/`LoadMarks`/`ListScopes` 返回空）；错误时如实报错。
- 只读子命令改用 `openRepoDBReadOnly`：`list`、`export`、`summary`（经 `resolveCommentScope` 变体 `resolveCommentScopeReadOnly`）、`show`、`sessions`、`scopes`（仅列表模式：`scopes --prune` 仍用写打开）。
- `resolveCommentScope` 拆为 `resolveCommentScope(readOnly bool, ...)` 或新增 `resolveCommentScopeRO`：只读命令用 RO；`send --dry-run` 也只读（dry-run 不写 copy），`send` 正常路径写 `.git/diffwalk/comments.md`（非 DB）但仍读评论——保持 RO 即可（send 不写 DB）。
- `scopeFromFlag` 在 db 为 nil 时跳过 `ListScopes`（已 nil-safe）。
- 范围/解析逻辑不变；输出逐字节不变。
- 测试：`cmd/diffwalk/comment_readonly_test.go`：fresh home 上 `list/export/summary/show/sessions/scopes` 不建库、不建目录；已有库上行为不变（与旧测试一致的回归）；写命令（add/reply/resolve/delete）仍会建库；`send --dry-run` 不建库？—— send 需要打开 DB 读评论（RO 即可，不建库）；`scopes --prune` 仍用写打开。
- 文档：README 与 `commentUsage` 说明只读子命令不创建数据库。

## Assumptions

- 只读命令在 DB 文件不存在时输出空数据（与 `comment review` 一致），而不是报错。
- `store.OpenReadOnly` 对损坏/不可读 DB 的行为不变（doctor 已验证）；只读命令在 DB 损坏时仍按既有 `LoadComments` 容错返回空（不新增错误）——保持现状以不破坏现有用法。
- `comment send` 非 dry-run 仍用 RO 打开 DB（它不写 DB），保持只读语义扩展。
