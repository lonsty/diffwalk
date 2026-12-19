# Design

## Context

`cmdShow` 目前直接 `db.GetComment(id)` 并调用 `toCLIComment(cm, "", false, true)`。`toCLIComment` 的 `outdated` 需要 `outdatedMap(spec, comments)`；该函数按范围加载评论并返回文件路径→ID→bool。`store.DB` 能按 `repo_key + id` 查评论但不知道其 `scope_key`。

## Goals / Non-Goals

**Goals:**
- `show` 接受与 `list` 相同范围标志。
- 当评论所在范围等于用于判定的范围时给出真实 `scope`/`outdated`；否则 `outdatedUnknown=true`。
- 移除存储层三个未使用字段。

**Non-Goals:**
- 不改变 `show` 跨范围按 ID 可见的行为（仅限当前仓库）。
- 不改变 `list` 的输出。

## Decisions

### 1. 按 ID 查范围键

在 `internal/store` 增加 `CommentScope(id) (string, error)`：`SELECT scope_key FROM comments WHERE repo_key=? AND id=?`，无行返回 `ErrCommentNotFound`。`cmdShow` 调用它取得 `commentScope`。

### 2. 判定 outdated

`cmdShow` 用与 `list` 相同的标志解析 `scopeSpec`（`deriveScope` 或 `--scope`）。若 `spec.key == commentScope`，则加载该范围评论并用 `outdatedMap(spec, comments)` 计算该评论的 outdated（按 `cm.Path`/`cm.ID`），`scope` 用 `spec.key`、`outdatedUnknown=false`；否则 `scope` 用 `commentScope`、`outdated=false`、`outdatedUnknown=true`。范围标志解析错误按 `list` 的规则报错退出。

### 3. 文本输出

`show` 文本输出增加 `scope: <scope>` 行；当 `outdated` 已知且为 true 时在 `status` 后追加 ` (outdated)`，`outdatedUnknown` 时无需额外文案。

## Risks / Trade-offs

- [`show` 默认推导范围在无 ref/非 git 仓库中可能失败] → 与 `list` 同一路径；`show` 需要仓库，`openRepoDB` 已保证在仓库内；若 `deriveScope` 失败则报错（与 `list` 一致）。
- [额外一次 `LoadComments` 读取] → 仅针对 `show`，开销可忽略。
